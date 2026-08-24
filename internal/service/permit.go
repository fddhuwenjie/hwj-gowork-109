package service

import (
	"context"

	"hwj-gowork-109/internal/audit"
	"hwj-gowork-109/internal/domain"
	"hwj-gowork-109/internal/httpx"
	"hwj-gowork-109/internal/sqlite"
)

// GetPermit 查询开通许可。
func (s *Service) GetPermit(ctx context.Context, id int64) (*domain.Permit, error) {
	p, err := s.db.Repos().GetPermit(ctx, id)
	if err != nil {
		return nil, mapErr(err)
	}
	return p, nil
}

// ListPermits 分页查询开通许可。
func (s *Service) ListPermits(ctx context.Context, f sqlite.PermitFilter, cursor int64, limit int) ([]domain.Permit, error) {
	items, err := s.db.Repos().ListPermits(ctx, f, cursor, limit)
	if err != nil {
		return nil, mapErr(err)
	}
	return items, nil
}

// RevokePermit 撤销开通许可（乐观锁 + 审计）。
func (s *Service) RevokePermit(ctx context.Context, id, version int64, actor, reason string) error {
	if reason == "" {
		return httpx.Validation("撤销原因不能为空")
	}
	return mapErr(s.db.WithinTx(ctx, func(tx *sqlite.Repos) error {
		p, err := tx.GetPermit(ctx, id)
		if err != nil {
			return err
		}
		if p.Version != version {
			return sqlite.ErrVersionConflict
		}
		if _, err := domain.CheckTransition(domain.EntityPermit, p.Status, "revoke"); err != nil {
			return transitionErr(err)
		}
		if err := tx.RevokePermit(ctx, id, version, reason, s.now()); err != nil {
			return err
		}
		return audit.Record(ctx, tx, domain.EntityPermit, id, "revoke", actor, p, nil, s.now())
	}))
}
