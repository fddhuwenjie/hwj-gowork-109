package service

import (
	"context"
	"fmt"

	"hwj-gowork-109/internal/audit"
	"hwj-gowork-109/internal/domain"
	"hwj-gowork-109/internal/httpx"
	"hwj-gowork-109/internal/rules"
	"hwj-gowork-109/internal/sqlite"
)

// 参与同分区重叠校验的窗口状态。
var overlapStatuses = []string{
	domain.WindowStatusApplied,
	domain.WindowStatusGranted,
	domain.WindowStatusActive,
}

// ApplyWindow 申请天窗窗口。
// 校验：计划已批准、分区属于计划冻结集合、时长符合规则快照、同分区窗口不重叠。
func (s *Service) ApplyWindow(ctx context.Context, planID, zoneID, startAt, endAt int64) (*domain.Window, error) {
	if endAt <= startAt {
		return nil, httpx.Validation("窗口结束时间必须晚于开始时间")
	}
	var out *domain.Window
	err := s.db.WithinTx(ctx, func(tx *sqlite.Repos) error {
		plan, err := tx.GetPlan(ctx, planID)
		if err != nil {
			return err
		}
		if plan.Status != domain.PlanStatusApproved {
			return httpx.RuleViolation("检修计划未批准，不得申请天窗")
		}
		if !domain.ContainsID(plan.ZoneIDs(), zoneID) {
			return httpx.RuleViolation("供电分区不在计划冻结的分区集合内")
		}
		snapshot, err := plan.RuleSnapshot()
		if err != nil {
			return err
		}
		if err := rules.CheckWindowDuration(startAt, endAt, snapshot.WindowMaxHours); err != nil {
			return httpx.RuleViolation(err.Error())
		}
		overlaps, err := tx.OverlappingWindows(ctx, zoneID, startAt, endAt, 0, overlapStatuses...)
		if err != nil {
			return err
		}
		if len(overlaps) > 0 {
			return httpx.RuleViolation(fmt.Sprintf("同一供电分区存在时间重叠的窗口: %d", overlaps[0].ID))
		}
		zone, err := tx.GetZone(ctx, zoneID)
		if err != nil {
			return err
		}
		adjacent, err := tx.AdjacentLineIDs(ctx, zone.LineID)
		if err != nil {
			return err
		}
		win := &domain.Window{
			PlanID: planID, ZoneID: zoneID, StartAt: startAt, EndAt: endAt,
			AdjacentLinesJSON: domain.EncodeIDs(adjacent), CreatedAt: s.now(),
		}
		out, err = tx.CreateWindow(ctx, win)
		if err != nil {
			return err
		}
		return audit.Record(ctx, tx, domain.EntityWindow, out.ID, "apply", "", nil, out, s.now())
	})
	if err != nil {
		return nil, mapErr(err)
	}
	return out, nil
}

// GetWindow 查询窗口。
func (s *Service) GetWindow(ctx context.Context, id int64) (*domain.Window, error) {
	win, err := s.db.Repos().GetWindow(ctx, id)
	if err != nil {
		return nil, mapErr(err)
	}
	return win, nil
}

// ListWindows 分页查询窗口。
func (s *Service) ListWindows(ctx context.Context, f sqlite.WindowFilter, cursor int64, limit int) ([]domain.Window, error) {
	items, err := s.db.Repos().ListWindows(ctx, f, cursor, limit)
	if err != nil {
		return nil, mapErr(err)
	}
	return items, nil
}

// GrantWindow 批准窗口：存在受影响邻线时必须完成邻线影响校核。
func (s *Service) GrantWindow(ctx context.Context, id, version int64, actor string,
	impactConfirmed bool, impactNote string) (*domain.Window, error) {
	var out *domain.Window
	err := s.db.WithinTx(ctx, func(tx *sqlite.Repos) error {
		win, err := tx.GetWindow(ctx, id)
		if err != nil {
			return err
		}
		if win.Version != version {
			return sqlite.ErrVersionConflict
		}
		if _, err := domain.CheckTransition(domain.EntityWindow, win.Status, "grant"); err != nil {
			return transitionErr(err)
		}
		if len(win.AdjacentLineIDs()) > 0 && !impactConfirmed {
			return httpx.RuleViolation(fmt.Sprintf("存在受影响邻线 %v，必须完成邻线影响校核后方可批准", win.AdjacentLineIDs()))
		}
		overlaps, err := tx.OverlappingWindows(ctx, win.ZoneID, win.StartAt, win.EndAt, win.ID,
			domain.WindowStatusGranted, domain.WindowStatusActive)
		if err != nil {
			return err
		}
		if len(overlaps) > 0 {
			return httpx.RuleViolation(fmt.Sprintf("批准时发现同分区窗口重叠: %d", overlaps[0].ID))
		}
		if err := tx.GrantWindow(ctx, id, version, actor, impactNote, impactConfirmed, s.now()); err != nil {
			return err
		}
		if err := audit.Record(ctx, tx, domain.EntityWindow, id, "grant", actor, win, nil, s.now()); err != nil {
			return err
		}
		out, err = tx.GetWindow(ctx, id)
		return err
	})
	if err != nil {
		return nil, mapErr(err)
	}
	return out, nil
}

// RejectWindow 驳回窗口。
func (s *Service) RejectWindow(ctx context.Context, id, version int64, actor, reason string) error {
	return mapErr(s.db.WithinTx(ctx, func(tx *sqlite.Repos) error {
		win, err := tx.GetWindow(ctx, id)
		if err != nil {
			return err
		}
		if win.Version != version {
			return sqlite.ErrVersionConflict
		}
		if _, err := domain.CheckTransition(domain.EntityWindow, win.Status, "reject"); err != nil {
			return transitionErr(err)
		}
		if err := tx.RejectWindow(ctx, id, version, actor, reason, s.now()); err != nil {
			return err
		}
		return audit.Record(ctx, tx, domain.EntityWindow, id, "reject", actor, win, nil, s.now())
	}))
}

// CancelWindow 取消窗口（仅 applied/granted 可取消）。
func (s *Service) CancelWindow(ctx context.Context, id, version int64, actor string) error {
	return mapErr(s.db.WithinTx(ctx, func(tx *sqlite.Repos) error {
		win, err := tx.GetWindow(ctx, id)
		if err != nil {
			return err
		}
		if win.Version != version {
			return sqlite.ErrVersionConflict
		}
		cancelStatus := win.Status
		cancelAction := "cancel"
		if _, err := domain.CheckTransition(domain.EntityWindow, cancelStatus, cancelAction); err != nil {
			return transitionErr(err)
		}
		if err := tx.TransitionWindow(ctx, id, version, win.Status, domain.WindowStatusCancelled, s.now()); err != nil {
			return err
		}
		return audit.Record(ctx, tx, domain.EntityWindow, id, "cancel", actor, win, nil, s.now())
	}))
}
