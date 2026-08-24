// Package audit 提供审计记录辅助能力。
package audit

import (
	"context"
	"encoding/json"

	"hwj-gowork-109/internal/domain"
	"hwj-gowork-109/internal/sqlite"
)

// Record 在给定仓储（可为事务内仓储）写入一条审计记录。
// before/after 会被序列化为 JSON；nil 表示空。
func Record(ctx context.Context, repos *sqlite.Repos, entity string, entityID int64,
	action, actor string, before, after any, now int64) error {
	a := &domain.Audit{
		Entity:    entity,
		EntityID:  entityID,
		Action:    action,
		Actor:     actor,
		CreatedAt: now,
	}
	if before != nil {
		if buf, err := json.Marshal(before); err == nil {
			a.BeforeJSON = string(buf)
		}
	}
	if after != nil {
		if buf, err := json.Marshal(after); err == nil {
			a.AfterJSON = string(buf)
		}
	}
	return repos.AddAudit(ctx, a)
}
