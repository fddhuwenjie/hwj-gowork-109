package sqlite

import (
	"context"
	"database/sql"

	"hwj-gowork-109/internal/domain"
)

// PowerRequestFilter 送电申请查询过滤。
type PowerRequestFilter struct {
	Status string
}

const powerRequestCols = `id, window_id, applied_by, applied_at, status, reviewer, reviewed_at,
	reject_reason, version, created_at, updated_at`

func scanPowerRequest(row interface{ Scan(...any) error }) (*domain.PowerRequest, error) {
	var p domain.PowerRequest
	err := row.Scan(&p.ID, &p.WindowID, &p.AppliedBy, &p.AppliedAt, &p.Status,
		&p.Reviewer, &p.ReviewedAt, &p.RejectReason, &p.Version, &p.CreatedAt, &p.UpdatedAt)
	if err != nil {
		return nil, err
	}
	return &p, nil
}

// CreatePowerRequest 创建送电申请（applied）。
func (r *Repos) CreatePowerRequest(ctx context.Context, p *domain.PowerRequest) (*domain.PowerRequest, error) {
	now := p.CreatedAt
	id, err := execInsert(ctx, r.q,
		`INSERT INTO power_requests(window_id, applied_by, applied_at, status, version, created_at, updated_at)
		 VALUES(?,?,?,?,1,?,?)`,
		p.WindowID, p.AppliedBy, p.AppliedAt, domain.PowerRequestStatusApplied, now, now)
	if err != nil {
		return nil, err
	}
	p.ID = id
	p.Status = domain.PowerRequestStatusApplied
	p.Version = 1
	p.UpdatedAt = now
	return p, nil
}

// GetPowerRequest 按 ID 查询送电申请。
func (r *Repos) GetPowerRequest(ctx context.Context, id int64) (*domain.PowerRequest, error) {
	p, err := scanPowerRequest(r.q.QueryRowContext(ctx,
		`SELECT `+powerRequestCols+` FROM power_requests WHERE id = ?`, id))
	if err != nil {
		if err == sql.ErrNoRows {
			return nil, ErrNotFound
		}
		return nil, err
	}
	return p, nil
}

// GetPowerRequestByWindow 查询窗口的送电申请。
func (r *Repos) GetPowerRequestByWindow(ctx context.Context, windowID int64) (*domain.PowerRequest, error) {
	p, err := scanPowerRequest(r.q.QueryRowContext(ctx,
		`SELECT `+powerRequestCols+` FROM power_requests WHERE window_id = ?`, windowID))
	if err != nil {
		if err == sql.ErrNoRows {
			return nil, ErrNotFound
		}
		return nil, err
	}
	return p, nil
}

// ListPowerRequests 稳定分页查询送电申请。
func (r *Repos) ListPowerRequests(ctx context.Context, f PowerRequestFilter, cursor int64, limit int) ([]domain.PowerRequest, error) {
	where, args := []string{}, []any{}
	if f.Status != "" {
		where = append(where, "status = ?")
		args = append(args, f.Status)
	}
	items := []domain.PowerRequest{}
	err := listQuery(ctx, r.q, `SELECT `+powerRequestCols+` FROM power_requests`,
		where, args, cursor, limit, func(rows *sql.Rows) error {
			for rows.Next() {
				p, err := scanPowerRequest(rows)
				if err != nil {
					return err
				}
				items = append(items, *p)
			}
			return nil
		})
	return items, err
}

// ReviewPowerRequest 送电复核（乐观锁），result 为 approved 或 rejected。
func (r *Repos) ReviewPowerRequest(ctx context.Context, id, version int64, reviewer, result, reason string, now int64) error {
	return execUpdate(ctx, r.q,
		`UPDATE power_requests SET status = ?, reviewer = ?, reviewed_at = ?, reject_reason = ?,
		 version = version + 1, updated_at = ?
		 WHERE id = ? AND version = ? AND status IN (?, ?)`,
		result, reviewer, now, reason, now, id, version, domain.PowerRequestStatusApplied, domain.PowerRequestStatusRejected)
}
