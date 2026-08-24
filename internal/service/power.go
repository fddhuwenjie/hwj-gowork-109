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

// ApplyPowerRequest 送电申请。
// 前置条件：全员签到、无未关闭缺陷、接地处于已确认状态。
func (s *Service) ApplyPowerRequest(ctx context.Context, windowID int64, appliedBy string) (*domain.PowerRequest, error) {
	if strings.TrimSpace(appliedBy) == "" {
		return nil, httpx.Validation("申请人不能为空")
	}
	var out *domain.PowerRequest
	err := s.db.WithinTx(ctx, func(tx *sqlite.Repos) error {
		win, err := tx.GetWindow(ctx, windowID)
		if err != nil {
			return err
		}
		if win.Status != domain.WindowStatusActive {
			return httpx.RuleViolation("窗口未处于作业中状态，不得申请送电")
		}
		groups, err := tx.WorkGroupsByWindow(ctx, windowID)
		if err != nil {
			return err
		}
		for _, g := range groups {
			checkins, err := tx.ListCheckIns(ctx, g.ID)
			if err != nil {
				return err
			}
			if missing := rules.AllSigned(g.Members(), checkins); len(missing) > 0 {
				return httpx.RuleViolation(fmt.Sprintf("作业组 %s 未完成签到: %v，不得申请送电", g.Name, missing))
			}
		}
		openDefects, err := tx.OpenDefectsByWindow(ctx, windowID)
		if err != nil {
			return err
		}
		if len(openDefects) > 0 {
			return httpx.RuleViolation(fmt.Sprintf("存在 %d 条未关闭缺陷，不得申请送电", len(openDefects)))
		}
		b, err := tx.GetBlockadeByWindow(ctx, windowID)
		if err != nil {
			return err
		}
		g, err := tx.GetGroundingByBlockade(ctx, b.ID)
		if err != nil {
			if err == sqlite.ErrNotFound {
				return httpx.RuleViolation("尚未完成验电接地确认，不得申请送电")
			}
			return err
		}
		if g.Status != domain.GroundingStatusConfirmed {
			return httpx.RuleViolation("接地措施未处于确认状态，不得申请送电")
		}
		if g.ValidUntil < s.now() {
			return httpx.RuleViolation("接地措施已过期，不得申请送电")
		}
		p := &domain.PowerRequest{
			WindowID: windowID, AppliedBy: appliedBy, AppliedAt: s.now(), CreatedAt: s.now(),
		}
		out, err = tx.CreatePowerRequest(ctx, p)
		if err != nil {
			return err
		}
		return audit.Record(ctx, tx, domain.EntityPowerRequest, out.ID, "apply", appliedBy, nil, out, s.now())
	})
	if err != nil {
		return nil, mapErr(err)
	}
	return out, nil
}

// GetPowerRequest 查询送电申请。
func (s *Service) GetPowerRequest(ctx context.Context, id int64) (*domain.PowerRequest, error) {
	p, err := s.db.Repos().GetPowerRequest(ctx, id)
	if err != nil {
		return nil, mapErr(err)
	}
	return p, nil
}

// ListPowerRequests 分页查询送电申请。
func (s *Service) ListPowerRequests(ctx context.Context, f sqlite.PowerRequestFilter, cursor int64, limit int) ([]domain.PowerRequest, error) {
	items, err := s.db.Repos().ListPowerRequests(ctx, f, cursor, limit)
	if err != nil {
		return nil, mapErr(err)
	}
	return items, nil
}

// reviewPowerRequest 送电复核公共逻辑；result 为 approve 或 reject。
func (s *Service) reviewPowerRequest(ctx context.Context, id, version int64, reviewer, result, reason string) error {
	if strings.TrimSpace(reviewer) == "" {
		return httpx.Validation("复核人不能为空")
	}
	return mapErr(s.db.WithinTx(ctx, func(tx *sqlite.Repos) error {
		p, err := tx.GetPowerRequest(ctx, id)
		if err != nil {
			return err
		}
		if p.Version != version {
			return sqlite.ErrVersionConflict
		}
		action := "approve"
		to := domain.PowerRequestStatusApproved
		if result == "reject" {
			action = "reject"
			to = domain.PowerRequestStatusRejected
			if strings.TrimSpace(reason) == "" {
				return httpx.Validation("驳回原因不能为空")
			}
		}
		if p.Status == domain.PowerRequestStatusApplied {
			if _, err := domain.CheckTransition(domain.EntityPowerRequest, p.Status, action); err != nil {
				return transitionErr(err)
			}
		}
		// 双人制衡：复核人必须与验电人不同。
		b, err := tx.GetBlockadeByWindow(ctx, p.WindowID)
		if err != nil {
			return err
		}
		g, err := tx.GetGroundingByBlockade(ctx, b.ID)
		if err != nil {
			return err
		}
		if err := rules.CheckSamePerson("送电复核人", reviewer, "验电人", g.Verifier); err != nil {
			return httpx.RuleViolation(err.Error())
		}
		if err := tx.ReviewPowerRequest(ctx, id, version, reviewer, to, reason, s.now()); err != nil {
			return err
		}
		return audit.Record(ctx, tx, domain.EntityPowerRequest, id, action, reviewer, p, nil, s.now())
	}))
}

// ApprovePowerRequest 送电复核通过。
func (s *Service) ApprovePowerRequest(ctx context.Context, id, version int64, reviewer string) error {
	return s.reviewPowerRequest(ctx, id, version, reviewer, "approve", "")
}

// RejectPowerRequest 送电复核驳回。
func (s *Service) RejectPowerRequest(ctx context.Context, id, version int64, reviewer, reason string) error {
	return s.reviewPowerRequest(ctx, id, version, reviewer, "reject", reason)
}
