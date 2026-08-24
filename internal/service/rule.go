package service

import (
	"context"
	"encoding/json"
	"strings"

	"hwj-gowork-109/internal/audit"
	"hwj-gowork-109/internal/domain"
	"hwj-gowork-109/internal/httpx"
	"hwj-gowork-109/internal/sqlite"
)

// CreateRuleVersion 新建检修规则版本。
func (s *Service) CreateRuleVersion(ctx context.Context, lineID int64, versionNo string, content domain.RuleContent) (*domain.RuleVersion, error) {
	ruleVersionNo := strings.TrimSpace(versionNo)
	if ruleVersionNo == "" {
		return nil, httpx.Validation("规则版本号不能为空")
	}
	if err := content.Validate(); err != nil {
		return nil, httpx.Validation(err.Error())
	}
	if _, err := s.db.Repos().GetLine(ctx, lineID); err != nil {
		return nil, mapErr(err)
	}
	buf, err := json.Marshal(content)
	if err != nil {
		return nil, httpx.Internal(err)
	}
	rv, err := s.db.Repos().CreateRuleVersion(ctx, lineID, versionNo, string(buf), s.now())
	if err != nil {
		return nil, mapErr(err)
	}
	return rv, nil
}

// GetRuleVersion 查询规则版本。
func (s *Service) GetRuleVersion(ctx context.Context, id int64) (*domain.RuleVersion, error) {
	rv, err := s.db.Repos().GetRuleVersion(ctx, id)
	if err != nil {
		return nil, mapErr(err)
	}
	return rv, nil
}

// ListRuleVersions 分页查询规则版本。
func (s *Service) ListRuleVersions(ctx context.Context, f sqlite.RuleFilter, cursor int64, limit int) ([]domain.RuleVersion, error) {
	items, err := s.db.Repos().ListRuleVersions(ctx, f, cursor, limit)
	if err != nil {
		return nil, mapErr(err)
	}
	return items, nil
}

// ActivateRuleVersion 启用规则版本；旧启用版本同事务退役。
func (s *Service) ActivateRuleVersion(ctx context.Context, id int64, actor string) error {
	return mapErr(s.db.WithinTx(ctx, func(tx *sqlite.Repos) error {
		rv, err := tx.GetRuleVersion(ctx, id)
		if err != nil {
			return err
		}
		if rv.Status == domain.RuleStatusActive {
			return httpx.StateConflict("该规则版本已处于启用状态")
		}
		if _, err := domain.CheckTransition(domain.EntityRuleVersion, rv.Status, "activate"); err != nil {
			return transitionErr(err)
		}
		if err := tx.ActivateRuleVersion(ctx, id, rv.LineID, s.now()); err != nil {
			return err
		}
		return audit.Record(ctx, tx, domain.EntityRuleVersion, id, "activate", actor, rv, nil, s.now())
	}))
}
