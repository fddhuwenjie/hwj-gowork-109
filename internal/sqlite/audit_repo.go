package sqlite

import (
	"context"
	"database/sql"

	"hwj-gowork-109/internal/domain"
)

// AuditFilter 审计查询过滤。
type AuditFilter struct {
	Entity   string
	EntityID int64
}

// AddAudit 写入审计记录。
func (r *Repos) AddAudit(ctx context.Context, a *domain.Audit) error {
	id, err := execInsert(ctx, r.q,
		`INSERT INTO audits(entity, entity_id, action, actor, before_json, after_json, created_at)
		 VALUES(?,?,?,?,?,?,?)`,
		a.Entity, a.EntityID, a.Action, a.Actor, a.BeforeJSON, a.AfterJSON, a.CreatedAt)
	if err != nil {
		return err
	}
	a.ID = id
	return nil
}

// ListAudits 稳定分页查询审计。
func (r *Repos) ListAudits(ctx context.Context, f AuditFilter, cursor int64, limit int) ([]domain.Audit, error) {
	where, args := []string{}, []any{}
	if f.Entity != "" {
		where = append(where, "entity = ?")
		args = append(args, f.Entity)
	}
	if f.EntityID > 0 {
		where = append(where, "entity_id = ?")
		args = append(args, f.EntityID)
	}
	items := []domain.Audit{}
	err := listQuery(ctx, r.q,
		`SELECT id, entity, entity_id, action, actor, before_json, after_json, created_at FROM audits`,
		where, args, cursor, limit, func(rows *sql.Rows) error {
			for rows.Next() {
				var a domain.Audit
				if err := rows.Scan(&a.ID, &a.Entity, &a.EntityID, &a.Action, &a.Actor,
					&a.BeforeJSON, &a.AfterJSON, &a.CreatedAt); err != nil {
					return err
				}
				items = append(items, a)
			}
			return nil
		})
	return items, err
}

// AddNotification 写入作业告警。
func (r *Repos) AddNotification(ctx context.Context, n *domain.Notification) error {
	id, err := execInsert(ctx, r.q,
		`INSERT INTO notifications(job_type, ref_entity, ref_id, message, created_at) VALUES(?,?,?,?,?)`,
		n.JobType, n.RefEntity, n.RefID, n.Message, n.CreatedAt)
	if err != nil {
		return err
	}
	n.ID = id
	return nil
}

// NotificationExists 判断同类告警是否已存在（用于周期扫描去重）。
func (r *Repos) NotificationExists(ctx context.Context, jobType, refEntity string, refID int64) (bool, error) {
	var n int
	err := scanOne(r.q.QueryRowContext(ctx,
		`SELECT COUNT(*) FROM notifications WHERE job_type = ? AND ref_entity = ? AND ref_id = ?`,
		jobType, refEntity, refID), &n)
	if err != nil {
		return false, err
	}
	return n > 0, nil
}

// ListNotifications 稳定分页查询告警。
func (r *Repos) ListNotifications(ctx context.Context, jobType string, cursor int64, limit int) ([]domain.Notification, error) {
	where, args := []string{}, []any{}
	if jobType != "" {
		where = append(where, "job_type = ?")
		args = append(args, jobType)
	}
	items := []domain.Notification{}
	err := listQuery(ctx, r.q,
		`SELECT id, job_type, ref_entity, ref_id, message, created_at FROM notifications`,
		where, args, cursor, limit, func(rows *sql.Rows) error {
			for rows.Next() {
				var n domain.Notification
				if err := rows.Scan(&n.ID, &n.JobType, &n.RefEntity, &n.RefID, &n.Message, &n.CreatedAt); err != nil {
					return err
				}
				items = append(items, n)
			}
			return nil
		})
	return items, err
}
