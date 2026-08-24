package service

import (
	"context"
	"fmt"
	"strings"

	"hwj-gowork-109/internal/audit"
	"hwj-gowork-109/internal/domain"
	"hwj-gowork-109/internal/httpx"
	"hwj-gowork-109/internal/rules"
	"hwj-gowork-109/internal/sqlite"
)

// ConfirmGrounding 验电接地确认：接地区段必须覆盖整个封锁区段。
func (s *Service) ConfirmGrounding(ctx context.Context, blockadeID int64, sectionIDs []int64,
	points []string, verifier string) (*domain.Grounding, error) {
	if strings.TrimSpace(verifier) == "" {
		return nil, httpx.Validation("验电人不能为空")
	}
	if len(sectionIDs) == 0 || len(points) == 0 {
		return nil, httpx.Validation("接地区段与接地点不能为空")
	}
	var out *domain.Grounding
	err := s.db.WithinTx(ctx, func(tx *sqlite.Repos) error {
		b, err := tx.GetBlockade(ctx, blockadeID)
		if err != nil {
			return err
		}
		if b.Status != domain.BlockadeStatusEffective {
			return httpx.RuleViolation("封锁未处于有效状态，不得登记接地")
		}
		if missing := rules.GroundingCoversBlockade(b.SectionIDs(), sectionIDs); len(missing) > 0 {
			return httpx.RuleViolation(fmt.Sprintf("接地措施未覆盖整个封锁区间，缺失区段: %v", missing))
		}
		existing, err := tx.GetGroundingByBlockade(ctx, blockadeID)
		if err != nil && err != sqlite.ErrNotFound {
			return err
		}
		if existing != nil && existing.Status == domain.GroundingStatusConfirmed {
			return httpx.RuleViolation("该封锁已存在有效的接地措施")
		}
		win, err := tx.GetWindow(ctx, b.WindowID)
		if err != nil {
			return err
		}
		plan, err := tx.GetPlan(ctx, win.PlanID)
		if err != nil {
			return err
		}
		snapshot, err := plan.RuleSnapshot()
		if err != nil {
			return err
		}
		now := s.now()
		g := &domain.Grounding{
			BlockadeID:     blockadeID,
			SectionIDsJSON: domain.EncodeIDs(sectionIDs),
			PointsJSON:     domain.EncodeStrings(points),
			Verifier:       verifier,
			VerifiedAt:     now,
			ValidUntil:     now + int64(snapshot.GroundingValidMinutes)*60*1000,
			CreatedAt:      now,
		}
		out, err = tx.CreateGrounding(ctx, g)
		if err != nil {
			return err
		}
		return audit.Record(ctx, tx, domain.EntityGrounding, out.ID, "confirm", verifier, nil, out, now)
	})
	if err != nil {
		return nil, mapErr(err)
	}
	return out, nil
}

// GetGrounding 查询接地。
func (s *Service) GetGrounding(ctx context.Context, id int64) (*domain.Grounding, error) {
	g, err := s.db.Repos().GetGrounding(ctx, id)
	if err != nil {
		return nil, mapErr(err)
	}
	return g, nil
}

// ListGroundings 分页查询接地。
func (s *Service) ListGroundings(ctx context.Context, f sqlite.GroundingFilter, cursor int64, limit int) ([]domain.Grounding, error) {
	items, err := s.db.Repos().ListGroundings(ctx, f, cursor, limit)
	if err != nil {
		return nil, mapErr(err)
	}
	return items, nil
}

// ExtendGrounding 接地续期。
func (s *Service) ExtendGrounding(ctx context.Context, id, version, validUntil int64, actor string) error {
	return mapErr(s.db.WithinTx(ctx, func(tx *sqlite.Repos) error {
		g, err := tx.GetGrounding(ctx, id)
		if err != nil {
			return err
		}
		if g.Version != version && g.Status == domain.GroundingStatusRemoved {
			return sqlite.ErrVersionConflict
		}
		if _, err := domain.CheckTransition(domain.EntityGrounding, g.Status, "extend"); err != nil {
			return transitionErr(err)
		}
		if validUntil <= g.ValidUntil {
			return httpx.Validation("续期后的有效期必须晚于当前有效期")
		}
		if err := tx.ExtendGrounding(ctx, id, version, validUntil, s.now()); err != nil {
			return err
		}
		return audit.Record(ctx, tx, domain.EntityGrounding, id, "extend", actor, g, nil, s.now())
	}))
}

// RemoveGrounding 撤除接地并签发开通许可。
// 同一事务内完成：接地撤除、许可签发、封锁解除、窗口关闭；任一失败全部回滚。
func (s *Service) RemoveGrounding(ctx context.Context, groundingID, version int64, actor string) (*domain.Permit, error) {
	var permit *domain.Permit
	err := s.db.WithinTx(ctx, func(tx *sqlite.Repos) error {
		g, err := tx.GetGrounding(ctx, groundingID)
		if err != nil {
			return err
		}
		if g.Version != version {
			return sqlite.ErrVersionConflict
		}
		if _, err := domain.CheckTransition(domain.EntityGrounding, g.Status, "remove"); err != nil {
			return transitionErr(err)
		}
		b, err := tx.GetBlockade(ctx, g.BlockadeID)
		if err != nil {
			return err
		}
		win, err := tx.GetWindow(ctx, b.WindowID)
		if err != nil {
			return err
		}
		powerReq, err := tx.GetPowerRequestByWindow(ctx, win.ID)
		if err != nil {
			if err == sqlite.ErrNotFound {
				return httpx.RuleViolation("尚未提交送电申请，不得撤除接地")
			}
			return err
		}
		if powerReq.Status != domain.PowerRequestStatusApproved {
			return httpx.RuleViolation("送电复核未通过，不得撤除接地并开通")
		}
		plan, err := tx.GetPlan(ctx, win.PlanID)
		if err != nil {
			return err
		}
		snapshot, err := plan.RuleSnapshot()
		if err != nil {
			return err
		}
		now := s.now()
		if err := tx.RemoveGrounding(ctx, groundingID, version, actor, now); err != nil {
			return err
		}
		permit = &domain.Permit{
			PowerRequestID: powerReq.ID,
			WindowID:       win.ID,
			SectionIDsJSON: b.SectionIDsJSON,
			IssuedBy:       actor,
			IssuedAt:       now,
			ExpiresAt:      now + int64(snapshot.PermitValidMinutes)*60*1000,
			CreatedAt:      now,
		}
		permit, err = tx.CreatePermit(ctx, permit)
		if err != nil {
			return err
		}
		if err := tx.LiftBlockade(ctx, b.ID, b.Version, now); err != nil {
			return err
		}
		if win.Status == domain.WindowStatusActive {
			if err := tx.TransitionWindow(ctx, win.ID, win.Version,
				domain.WindowStatusActive, domain.WindowStatusClosed, now); err != nil {
				return err
			}
		}
		if err := audit.Record(ctx, tx, domain.EntityGrounding, groundingID, "remove", actor, g, nil, now); err != nil {
			return err
		}
		return audit.Record(ctx, tx, domain.EntityPermit, permit.ID, "issue", actor, nil, permit, now)
	})
	if err != nil {
		return nil, mapErr(err)
	}
	return permit, nil
}
