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

// IssueBlockade 下达封锁命令。
// 同一事务内完成：封锁生效、窗口启用（granted→active）、作业组开工（formed→working）。
// 任一环节失败全部回滚。
func (s *Service) IssueBlockade(ctx context.Context, windowID int64, commandNo, issuedBy string,
	sectionIDs []int64) (*domain.Blockade, error) {
	if strings.TrimSpace(commandNo) == "" || strings.TrimSpace(issuedBy) == "" {
		return nil, httpx.Validation("封锁命令号与下达人不能为空")
	}
	if len(sectionIDs) == 0 {
		return nil, httpx.Validation("封锁区段集合不能为空")
	}
	var out *domain.Blockade
	err := s.db.WithinTx(ctx, func(tx *sqlite.Repos) error {
		win, err := tx.GetWindow(ctx, windowID)
		if err != nil {
			return err
		}
		if _, err := domain.CheckTransition(domain.EntityWindow, win.Status, "activate"); err != nil {
			return transitionErr(err)
		}
		plan, err := tx.GetPlan(ctx, win.PlanID)
		if err != nil {
			return err
		}
		if missing := rules.BlockadeCoversPlan(plan.SectionIDs(), sectionIDs); len(missing) > 0 {
			return httpx.RuleViolation(fmt.Sprintf("封锁区段未覆盖计划影响区段: %v", missing))
		}
		zoneSections, err := tx.ZoneSectionIDs(ctx, win.ZoneID)
		if err != nil {
			return err
		}
		if extra := rules.MissingIDs(sectionIDs, zoneSections); len(extra) > 0 {
			return httpx.RuleViolation(fmt.Sprintf("封锁区段超出分区覆盖范围: %v", extra))
		}
		snapshot, err := plan.RuleSnapshot()
		if err != nil {
			return err
		}
		now := s.now()
		// 先推进窗口与作业组状态，再落封锁命令；
		// 任何一步失败由事务完整回滚（如命令号重复时窗口保持 granted）。
		if err := tx.TransitionWindow(ctx, windowID, win.Version,
			domain.WindowStatusGranted, domain.WindowStatusActive, now); err != nil {
			return err
		}
		groups, err := tx.WorkGroupsByWindow(ctx, windowID)
		if err != nil {
			return err
		}
		for _, g := range groups {
			if g.Status == domain.WorkGroupStatusFormed {
				if err := tx.TransitionWorkGroup(ctx, g.ID, g.Version,
					domain.WorkGroupStatusFormed, domain.WorkGroupStatusWorking, now); err != nil {
					return err
				}
			}
		}
		b := &domain.Blockade{
			WindowID: windowID, ZoneID: win.ZoneID,
			SectionIDsJSON: domain.EncodeIDs(sectionIDs),
			CommandNo:      commandNo, IssuedBy: issuedBy, IssuedAt: now,
			LiftDeadlineAt: now + int64(snapshot.BlockadeMaxHours)*3600*1000,
			CreatedAt:      now,
		}
		out, err = tx.CreateBlockade(ctx, b)
		if err != nil {
			return err
		}
		if err := audit.Record(ctx, tx, domain.EntityBlockade, out.ID, "issue", issuedBy, nil, out, now); err != nil {
			return err
		}
		return audit.Record(ctx, tx, domain.EntityWindow, windowID, "activate", issuedBy, win, nil, now)
	})
	if err != nil {
		return nil, mapErr(err)
	}
	return out, nil
}

// GetBlockade 查询封锁。
func (s *Service) GetBlockade(ctx context.Context, id int64) (*domain.Blockade, error) {
	b, err := s.db.Repos().GetBlockade(ctx, id)
	if err != nil {
		return nil, mapErr(err)
	}
	return b, nil
}

// GetBlockadeByWindow 查询窗口对应的封锁。
func (s *Service) GetBlockadeByWindow(ctx context.Context, windowID int64) (*domain.Blockade, error) {
	b, err := s.db.Repos().GetBlockadeByWindow(ctx, windowID)
	if err != nil {
		return nil, mapErr(err)
	}
	return b, nil
}

// ListBlockades 分页查询封锁。
func (s *Service) ListBlockades(ctx context.Context, f sqlite.BlockadeFilter, cursor int64, limit int) ([]domain.Blockade, error) {
	items, err := s.db.Repos().ListBlockades(ctx, f, cursor, limit)
	if err != nil {
		return nil, mapErr(err)
	}
	return items, nil
}

// LiftBlockade 手工解除封锁：仅当接地已撤除或不存在时允许（正常路径由许可签发联动）。
func (s *Service) LiftBlockade(ctx context.Context, id, version int64, actor string) error {
	return mapErr(s.db.WithinTx(ctx, func(tx *sqlite.Repos) error {
		b, err := tx.GetBlockade(ctx, id)
		if err != nil {
			return err
		}
		blockadeVersion := version
		if b.Version != blockadeVersion {
			return sqlite.ErrVersionConflict
		}
		if _, err := domain.CheckTransition(domain.EntityBlockade, b.Status, "lift"); err != nil {
			return transitionErr(err)
		}
		g, err := tx.GetGroundingByBlockade(ctx, id)
		if err != nil && err != sqlite.ErrNotFound {
			return err
		}
		if g != nil && g.Status == domain.GroundingStatusConfirmed {
			return httpx.RuleViolation("接地措施尚未撤除，不得解除封锁")
		}
		if err := tx.LiftBlockade(ctx, id, version, s.now()); err != nil {
			return err
		}
		return audit.Record(ctx, tx, domain.EntityBlockade, id, "lift", actor, b, nil, s.now())
	}))
}
