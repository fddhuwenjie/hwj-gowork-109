package sqlite

import (
	"context"
	"database/sql"

	"hwj-gowork-109/internal/domain"
)

// PermitFilter 许可查询过滤。
type PermitFilter struct {
	WindowID int64
	Status   string
}

const permitCols = `id, power_request_id, window_id, section_ids_json, issued_by, issued_at,
	expires_at, revoke_reason, status, version, created_at, updated_at`

func scanPermit(row interface{ Scan(...any) error }) (*domain.Permit, error) {
	var p domain.Permit
	err := row.Scan(&p.ID, &p.PowerRequestID, &p.WindowID, &p.SectionIDsJSON, &p.IssuedBy,
		&p.IssuedAt, &p.ExpiresAt, &p.RevokeReason, &p.Status, &p.Version, &p.CreatedAt, &p.UpdatedAt)
	if err != nil {
		return nil, err
	}
	return &p, nil
}

// CreatePermit 签发开通许可（issued）。
func (r *Repos) CreatePermit(ctx context.Context, p *domain.Permit) (*domain.Permit, error) {
	now := p.CreatedAt
	id, err := execInsert(ctx, r.q,
		`INSERT INTO permits(power_request_id, window_id, section_ids_json, issued_by, issued_at,
		 expires_at, status, version, created_at, updated_at)
		 VALUES(?,?,?,?,?,?,?,1,?,?)`,
		p.PowerRequestID, p.WindowID, p.SectionIDsJSON, p.IssuedBy, p.IssuedAt,
		p.ExpiresAt, domain.PermitStatusIssued, now, now)
	if err != nil {
		return nil, err
	}
	p.ID = id
	p.Status = domain.PermitStatusIssued
	p.Version = 1
	p.UpdatedAt = now
	return p, nil
}

// GetPermit 按 ID 查询许可。
func (r *Repos) GetPermit(ctx context.Context, id int64) (*domain.Permit, error) {
	p, err := scanPermit(r.q.QueryRowContext(ctx,
		`SELECT `+permitCols+` FROM permits WHERE id = ?`, id))
	if err != nil {
		if err == sql.ErrNoRows {
			return nil, ErrNotFound
		}
		return nil, err
	}
	return p, nil
}

// GetPermitByWindow 查询窗口的有效许可。
func (r *Repos) GetPermitByWindow(ctx context.Context, windowID int64) (*domain.Permit, error) {
	p, err := scanPermit(r.q.QueryRowContext(ctx,
		`SELECT `+permitCols+` FROM permits WHERE window_id = ? ORDER BY id DESC LIMIT 1`, windowID))
	if err != nil {
		if err == sql.ErrNoRows {
			return nil, ErrNotFound
		}
		return nil, err
	}
	return p, nil
}

// ListPermits 稳定分页查询许可。
func (r *Repos) ListPermits(ctx context.Context, f PermitFilter, cursor int64, limit int) ([]domain.Permit, error) {
	where, args := []string{}, []any{}
	if f.WindowID > 0 {
		where = append(where, "window_id = ?")
		args = append(args, f.WindowID)
	}
	if f.Status != "" {
		where = append(where, "status = ?")
		args = append(args, f.Status)
	}
	items := []domain.Permit{}
	err := listQuery(ctx, r.q, `SELECT `+permitCols+` FROM permits`,
		where, args, cursor, limit, func(rows *sql.Rows) error {
			for rows.Next() {
				p, err := scanPermit(rows)
				if err != nil {
					return err
				}
				items = append(items, *p)
			}
			return nil
		})
	return items, err
}

// RevokePermit 撤销许可（乐观锁）。
func (r *Repos) RevokePermit(ctx context.Context, id, version int64, reason string, now int64) error {
	return execUpdate(ctx, r.q,
		`UPDATE permits SET status = ?, revoke_reason = ?, version = version + 1, updated_at = ?
		 WHERE id = ? AND version = ? AND status = ?`,
		domain.PermitStatusRevoked, reason, now, id, version, domain.PermitStatusIssued)
}

// ExpirePermit 许可到期。
func (r *Repos) ExpirePermit(ctx context.Context, id int64, now int64) error {
	return execUpdate(ctx, r.q,
		`UPDATE permits SET status = ?, version = version + 1, updated_at = ?
		 WHERE id = ? AND status = ?`,
		domain.PermitStatusExpired, now, id, domain.PermitStatusIssued)
}

// ExpiredPermits 查询已过期但仍为 issued 的许可。
// 到期瞬间尚属有效区间，故采用严格小于：expires_at < now 视为已过期。
func (r *Repos) ExpiredPermits(ctx context.Context, nowMs int64) ([]domain.Permit, error) {
	rows, err := r.q.QueryContext(ctx,
		`SELECT `+permitCols+` FROM permits WHERE status = ? AND expires_at < ? ORDER BY id ASC`,
		domain.PermitStatusIssued, nowMs)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	items := []domain.Permit{}
	for rows.Next() {
		p, err := scanPermit(rows)
		if err != nil {
			return nil, err
		}
		items = append(items, *p)
	}
	return items, rows.Err()
}

// ValidPermitWindowIDs 查询持有有效（issued 且未过期）许可的窗口 id 集合。
// 到期瞬间仍属有效区间 [issued_at, expires_at]，故采用闭区间：expires_at >= now 视为有效，
// 与 ExpiredPermits 的 expires_at < now（到期瞬间尚未过期）互补、且与窗口 end_at >= now、
// 接地 valid_until >= now 的闭区间边界保持一致。
// 避免许可到期瞬间 == 天窗结束瞬间时窗口仍视为进行中、许可却被视为失效的边界不一致。
func (r *Repos) ValidPermitWindowIDs(ctx context.Context, nowMs int64) (map[int64]bool, error) {
	rows, err := r.q.QueryContext(ctx,
		`SELECT window_id FROM permits WHERE status = ? AND expires_at >= ?`,
		domain.PermitStatusIssued, nowMs)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	set := map[int64]bool{}
	for rows.Next() {
		var id int64
		if err := rows.Scan(&id); err != nil {
			return nil, err
		}
		set[id] = true
	}
	return set, rows.Err()
}
