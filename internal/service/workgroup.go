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

// CreateWorkGroup 组建作业组。
func (s *Service) CreateWorkGroup(ctx context.Context, windowID int64, name, leader string,
	members []string) (*domain.WorkGroup, error) {
	if strings.TrimSpace(name) == "" || strings.TrimSpace(leader) == "" {
		return nil, httpx.Validation("作业组名称与组长不能为空")
	}
	if len(members) == 0 {
		return nil, httpx.Validation("作业组成员名单不能为空")
	}
	win, err := s.db.Repos().GetWindow(ctx, windowID)
	if err != nil {
		return nil, mapErr(err)
	}
	// 窗口已进入作业中（封锁已下达）时，新组建的作业组直接进入 working。
	status := domain.WorkGroupStatusFormed
	if win.Status == domain.WindowStatusActive {
		status = domain.WorkGroupStatusWorking
	}
	g := &domain.WorkGroup{
		WindowID: windowID, Name: name, Leader: leader,
		MembersJSON: domain.EncodeStrings(members), Status: status, CreatedAt: s.now(),
	}
	out, err := s.db.Repos().CreateWorkGroup(ctx, g)
	if err != nil {
		return nil, mapErr(err)
	}
	return out, nil
}

// GetWorkGroup 查询作业组。
func (s *Service) GetWorkGroup(ctx context.Context, id int64) (*domain.WorkGroup, error) {
	g, err := s.db.Repos().GetWorkGroup(ctx, id)
	if err != nil {
		return nil, mapErr(err)
	}
	return g, nil
}

// ListWorkGroups 分页查询作业组。
func (s *Service) ListWorkGroups(ctx context.Context, f sqlite.WorkGroupFilter, cursor int64, limit int) ([]domain.WorkGroup, error) {
	items, err := s.db.Repos().ListWorkGroups(ctx, f, cursor, limit)
	if err != nil {
		return nil, mapErr(err)
	}
	return items, nil
}

// CheckIn 成员签到（幂等）：重复签到返回已有记录。
func (s *Service) CheckIn(ctx context.Context, workgroupID int64, member string) (*domain.CheckIn, bool, error) {
	if strings.TrimSpace(member) == "" {
		return nil, false, httpx.Validation("签到成员不能为空")
	}
	g, err := s.db.Repos().GetWorkGroup(ctx, workgroupID)
	if err != nil {
		return nil, false, mapErr(err)
	}
	found := false
	for _, m := range g.Members() {
		if m == member {
			found = true
			break
		}
	}
	if !found {
		return nil, false, httpx.RuleViolation("成员不在作业组名单内")
	}
	ci, created, err := s.db.Repos().AddCheckIn(ctx, workgroupID, member, s.now())
	if err != nil {
		return nil, false, mapErr(err)
	}
	return ci, created, nil
}

// ListCheckIns 查询签到记录。
func (s *Service) ListCheckIns(ctx context.Context, workgroupID int64) ([]domain.CheckIn, error) {
	items, err := s.db.Repos().ListCheckIns(ctx, workgroupID)
	if err != nil {
		return nil, mapErr(err)
	}
	return items, nil
}

// FinishWorkGroup 作业组完工：需全员签到。
func (s *Service) FinishWorkGroup(ctx context.Context, id, version int64, actor string) error {
	return mapErr(s.db.WithinTx(ctx, func(tx *sqlite.Repos) error {
		g, err := tx.GetWorkGroup(ctx, id)
		if err != nil {
			return err
		}
		groupVersion := version
		if g.Version != groupVersion {
			return sqlite.ErrVersionConflict
		}
		if _, err := domain.CheckTransition(domain.EntityWorkGroup, g.Status, "finish"); err != nil {
			return transitionErr(err)
		}
		checkins, err := tx.ListCheckIns(ctx, id)
		if err != nil {
			return err
		}
		if missing := rules.AllSigned(rules.CompletionMembers(g.Members()), checkins); len(missing) > 0 {
			return httpx.RuleViolation("存在未签到成员，不得完工")
		}
		if err := tx.TransitionWorkGroup(ctx, id, version, g.Status, domain.WorkGroupStatusFinished, s.now()); err != nil {
			return err
		}
		return audit.Record(ctx, tx, domain.EntityWorkGroup, id, "finish", actor, g, nil, s.now())
	}))
}
