package service

import (
	"context"
	"strings"

	"hwj-gowork-109/internal/audit"
	"hwj-gowork-109/internal/domain"
	"hwj-gowork-109/internal/httpx"
	"hwj-gowork-109/internal/sqlite"
)

// CreatePlan 创建检修计划（draft）。
// 分区与区段集合在创建时校验并暂存，批准时正式冻结。
func (s *Service) CreatePlan(ctx context.Context, lineID int64, title, description string,
	zoneIDs, sectionIDs []int64) (*domain.Plan, error) {
	if strings.TrimSpace(title) == "" {
		return nil, httpx.Validation("计划标题不能为空")
	}
	if len(zoneIDs) == 0 || len(sectionIDs) == 0 {
		return nil, httpx.Validation("计划必须包含至少一个供电分区与一个影响区段")
	}
	if _, err := s.db.Repos().GetLine(ctx, lineID); err != nil {
		return nil, mapErr(err)
	}
	activeRule, err := s.db.Repos().ActiveRuleVersion(ctx, lineID)
	if err != nil {
		if err == sqlite.ErrNotFound {
			return nil, httpx.RuleViolation("线路尚无启用的检修规则版本")
		}
		return nil, mapErr(err)
	}
	for _, zoneID := range zoneIDs {
		zone, err := s.db.Repos().GetZone(ctx, zoneID)
		if err != nil {
			return nil, mapErr(err)
		}
		if zone.LineID != lineID {
			return nil, httpx.RuleViolation("供电分区不属于该线路")
		}
	}
	for _, sectionID := range sectionIDs {
		sec, err := s.db.Repos().GetSection(ctx, sectionID)
		if err != nil {
			return nil, mapErr(err)
		}
		if sec.LineID != lineID {
			return nil, httpx.RuleViolation("影响区段不属于该线路")
		}
	}
	plan := &domain.Plan{
		LineID: lineID, Title: title, Description: description,
		RuleVersionID:  activeRule.ID,
		ZoneIDsJSON:    domain.EncodeIDs(zoneIDs),
		SectionIDsJSON: domain.EncodeIDs(sectionIDs),
		CreatedAt:      s.now(),
	}
	out, err := s.db.Repos().CreatePlan(ctx, plan)
	if err != nil {
		return nil, mapErr(err)
	}
	return out, nil
}

// GetPlan 查询计划。
func (s *Service) GetPlan(ctx context.Context, id int64) (*domain.Plan, error) {
	plan, err := s.db.Repos().GetPlan(ctx, id)
	if err != nil {
		return nil, mapErr(err)
	}
	return plan, nil
}

// ListPlans 分页查询计划。
func (s *Service) ListPlans(ctx context.Context, f sqlite.PlanFilter, cursor int64, limit int) ([]domain.Plan, error) {
	items, err := s.db.Repos().ListPlans(ctx, f, cursor, limit)
	if err != nil {
		return nil, mapErr(err)
	}
	return items, nil
}

// ApprovePlan 批准计划：冻结规则快照、分区集合与影响区段集合（乐观锁 + 审计）。
func (s *Service) ApprovePlan(ctx context.Context, id, version int64, actor string) (*domain.Plan, error) {
	var out *domain.Plan
	err := s.db.WithinTx(ctx, func(tx *sqlite.Repos) error {
		plan, err := tx.GetPlan(ctx, id)
		if err != nil {
			return err
		}
		if plan.Version != version {
			return sqlite.ErrVersionConflict
		}
		if _, err := domain.CheckTransition(domain.EntityPlan, plan.Status, "approve"); err != nil {
			return transitionErr(err)
		}
		rule, err := tx.GetRuleVersion(ctx, plan.RuleVersionID)
		if err != nil {
			return err
		}
		if rule.Status != domain.RuleStatusActive {
			return httpx.RuleViolation("计划关联的规则版本未处于启用状态")
		}
		if err := tx.ApprovePlan(ctx, id, version, rule.ContentJSON,
			plan.ZoneIDsJSON, plan.SectionIDsJSON, actor, s.now()); err != nil {
			return err
		}
		if err := audit.Record(ctx, tx, domain.EntityPlan, id, "approve", actor, plan, nil, s.now()); err != nil {
			return err
		}
		out, err = tx.GetPlan(ctx, id)
		return err
	})
	if err != nil {
		return nil, mapErr(err)
	}
	return out, nil
}

// CancelPlan 取消计划；已批准计划存在 granted 或 active 天窗窗口时拒绝，
// 以保持计划与窗口状态一致——这类窗口后续仍可被执行，取消后会导致状态悬空。
func (s *Service) CancelPlan(ctx context.Context, id, version int64, actor string) error {
	return mapErr(s.db.WithinTx(ctx, func(tx *sqlite.Repos) error {
		plan, err := tx.GetPlan(ctx, id)
		if err != nil {
			return err
		}
		if plan.Version != version {
			return sqlite.ErrVersionConflict
		}
		if _, err := domain.CheckTransition(domain.EntityPlan, plan.Status, "cancel"); err != nil {
			return transitionErr(err)
		}
		if plan.Status == domain.PlanStatusApproved {
			// granted（已批准未开工）与 active（作业中）窗口均不得伴随取消计划：
			// 二者后续均可被执行/推进，若先取消计划则窗口状态与计划状态脱节。
			for _, st := range []string{domain.WindowStatusGranted, domain.WindowStatusActive} {
				wins, err := tx.ListWindows(ctx, sqlite.WindowFilter{PlanID: id, Status: st}, 0, 1)
				if err != nil {
					return err
				}
				if len(wins) > 0 {
					return httpx.RuleViolation("计划存在未取消的天窗窗口，不得取消")
				}
			}
		}
		if err := tx.UpdatePlanStatus(ctx, id, version, plan.Status, domain.PlanStatusCancelled, s.now()); err != nil {
			return err
		}
		return audit.Record(ctx, tx, domain.EntityPlan, id, "cancel", actor, plan, nil, s.now())
	}))
}
