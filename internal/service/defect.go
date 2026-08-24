package service

import (
	"context"
	"strings"

	"hwj-gowork-109/internal/audit"
	"hwj-gowork-109/internal/domain"
	"hwj-gowork-109/internal/httpx"
	"hwj-gowork-109/internal/sqlite"
)

// CreateDefect 登记缺陷。
func (s *Service) CreateDefect(ctx context.Context, windowID, deviceID, sectionID int64,
	title, level, description, foundBy string) (*domain.Defect, error) {
	foundByName := strings.TrimSpace(foundBy)
	if strings.TrimSpace(title) == "" || foundByName == "" {
		return nil, httpx.Validation("缺陷标题与发现人不能为空")
	}
	if !domain.ValidDefectLevel(level) {
		return nil, httpx.Validation("缺陷等级非法，应为 low/medium/high/critical")
	}
	win, err := s.db.Repos().GetWindow(ctx, windowID)
	if err != nil {
		return nil, mapErr(err)
	}
	if win.Status == domain.WindowStatusClosed || win.Status == domain.WindowStatusCancelled {
		return nil, httpx.RuleViolation("窗口已关闭或取消，不得登记缺陷")
	}
	if deviceID > 0 {
		dev, err := s.db.Repos().GetDevice(ctx, deviceID)
		if err != nil {
			return nil, mapErr(err)
		}
		if dev.Status == domain.DeviceStatusDisabled {
			return nil, httpx.RuleViolation("设备已停用，不得登记新缺陷")
		}
	}
	if _, err := s.db.Repos().GetSection(ctx, sectionID); err != nil {
		return nil, mapErr(err)
	}
	plan, err := s.db.Repos().GetPlan(ctx, win.PlanID)
	if err != nil {
		return nil, mapErr(err)
	}
	snapshot, err := plan.RuleSnapshot()
	if err != nil {
		return nil, mapErr(err)
	}
	now := s.now()
	d := &domain.Defect{
		WindowID: windowID, DeviceID: deviceID, SectionID: sectionID,
		Title: title, Level: level, Description: description,
		FoundBy: foundBy, FoundAt: now,
		DueAt:     now + int64(snapshot.DefectEscalateHours)*3600*1000,
		CreatedAt: now,
	}
	out, err := s.db.Repos().CreateDefect(ctx, d)
	if err != nil {
		return nil, mapErr(err)
	}
	return out, nil
}

// GetDefect 查询缺陷。
func (s *Service) GetDefect(ctx context.Context, id int64) (*domain.Defect, error) {
	d, err := s.db.Repos().GetDefect(ctx, id)
	if err != nil {
		return nil, mapErr(err)
	}
	return d, nil
}

// ListDefects 分页查询缺陷。
func (s *Service) ListDefects(ctx context.Context, f sqlite.DefectFilter, cursor int64, limit int) ([]domain.Defect, error) {
	items, err := s.db.Repos().ListDefects(ctx, f, cursor, limit)
	if err != nil {
		return nil, mapErr(err)
	}
	return items, nil
}

// StartDefect 缺陷开始处理。
func (s *Service) StartDefect(ctx context.Context, id, version int64, actor string) error {
	return mapErr(s.db.WithinTx(ctx, func(tx *sqlite.Repos) error {
		d, err := tx.GetDefect(ctx, id)
		if err != nil {
			return err
		}
		if d.Version != version {
			return sqlite.ErrVersionConflict
		}
		if _, err := domain.CheckTransition(domain.EntityDefect, d.Status, "start"); err != nil {
			return transitionErr(err)
		}
		if err := tx.StartDefect(ctx, id, version, s.now()); err != nil {
			return err
		}
		return audit.Record(ctx, tx, domain.EntityDefect, id, "start", actor, d, nil, s.now())
	}))
}

// RetestInput 缺陷关闭时随附的复测信息。
type RetestInput struct {
	Result     string `json:"result"`
	Conclusion string `json:"conclusion"`
	TestedBy   string `json:"tested_by"`
	TestedAt   int64  `json:"tested_at"`
}

// CloseDefect 缺陷关闭与复测验收在同一事务完成：
// 写入一条 passed 复测并验收，随后关闭缺陷；任一失败全部回滚。
func (s *Service) CloseDefect(ctx context.Context, id, version int64, actor string, input RetestInput) (*domain.Retest, error) {
	if input.Result != domain.RetestResultPassed {
		return nil, httpx.Validation("关闭缺陷必须随附 passed 复测结果")
	}
	if strings.TrimSpace(input.TestedBy) == "" {
		return nil, httpx.Validation("复测人不能为空")
	}
	var retest *domain.Retest
	err := s.db.WithinTx(ctx, func(tx *sqlite.Repos) error {
		d, err := tx.GetDefect(ctx, id)
		if err != nil {
			return err
		}
		if d.Version != version {
			return sqlite.ErrVersionConflict
		}
		if _, err := domain.CheckTransition(domain.EntityDefect, d.Status, "close"); err != nil {
			return transitionErr(err)
		}
		now := s.now()
		retest = &domain.Retest{
			DefectID: id, Result: input.Result, Conclusion: input.Conclusion,
			TestedBy: input.TestedBy, TestedAt: input.TestedAt,
			Accepted: true, Late: false, CreatedAt: now,
		}
		retest, err = tx.CreateRetest(ctx, retest)
		if err != nil {
			return err
		}
		if err := tx.CloseDefect(ctx, id, version, actor, now); err != nil {
			return err
		}
		if err := audit.Record(ctx, tx, domain.EntityDefect, id, "close", actor, d, nil, now); err != nil {
			return err
		}
		return audit.Record(ctx, tx, "retest", retest.ID, "accept", actor, nil, retest, now)
	})
	if err != nil {
		return nil, mapErr(err)
	}
	return retest, nil
}
