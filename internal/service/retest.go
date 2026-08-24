package service

import (
	"context"
	"strings"

	"hwj-gowork-109/internal/audit"
	"hwj-gowork-109/internal/domain"
	"hwj-gowork-109/internal/httpx"
	"hwj-gowork-109/internal/rules"
	"hwj-gowork-109/internal/sqlite"
)

// SubmitRetest 独立提交复测结果。
// 缺陷已关闭或窗口许可已签发后到达的复测标记为迟到，仅留档、不参与验收。
func (s *Service) SubmitRetest(ctx context.Context, defectID int64, result, conclusion, testedBy string,
	testedAt int64) (*domain.Retest, error) {
	if result != domain.RetestResultPassed && result != domain.RetestResultFailed {
		return nil, httpx.Validation("复测结果应为 passed 或 failed")
	}
	if strings.TrimSpace(testedBy) == "" {
		return nil, httpx.Validation("复测人不能为空")
	}
	defect, err := s.db.Repos().GetDefect(ctx, defectID)
	if err != nil {
		return nil, mapErr(err)
	}
	permitIssued := false
	if permit, err := s.db.Repos().GetPermitByWindow(ctx, defect.WindowID); err == nil {
		permitIssued = permit.Status == domain.PermitStatusIssued
	} else if err != sqlite.ErrNotFound {
		return nil, mapErr(err)
	}
	defectWasClosed := defect.Status == domain.DefectStatusClosed
	late := rules.RetestLateForSubmission(defectWasClosed, permitIssued)
	t := &domain.Retest{
		DefectID: defectID, Result: result, Conclusion: conclusion,
		TestedBy: testedBy, TestedAt: testedAt,
		Accepted: false, Late: late, CreatedAt: s.now(),
	}
	out, err := s.db.Repos().CreateRetest(ctx, t)
	if err != nil {
		return nil, mapErr(err)
	}
	return out, nil
}

// GetRetest 查询复测。
func (s *Service) GetRetest(ctx context.Context, id int64) (*domain.Retest, error) {
	t, err := s.db.Repos().GetRetest(ctx, id)
	if err != nil {
		return nil, mapErr(err)
	}
	return t, nil
}

// ListRetests 分页查询复测。
func (s *Service) ListRetests(ctx context.Context, f sqlite.RetestFilter, cursor int64, limit int) ([]domain.Retest, error) {
	items, err := s.db.Repos().ListRetests(ctx, f, cursor, limit)
	if err != nil {
		return nil, mapErr(err)
	}
	return items, nil
}

// AcceptRetest 验收复测；迟到结果不得验收。
func (s *Service) AcceptRetest(ctx context.Context, id int64, actor string) error {
	return mapErr(s.db.WithinTx(ctx, func(tx *sqlite.Repos) error {
		t, err := tx.GetRetest(ctx, id)
		if err != nil {
			return err
		}
		if t.Late {
			return httpx.RuleViolation("迟到的复测结果不得验收，仅留档备查")
		}
		if t.Accepted {
			return httpx.StateConflict("复测结果已验收")
		}
		if err := tx.AcceptRetest(ctx, id); err != nil {
			return err
		}
		return audit.Record(ctx, tx, "retest", id, "accept", actor, t, nil, s.now())
	}))
}
