package sqlite

import (
	"context"
	"database/sql"

	"hwj-gowork-109/internal/domain"
)

// WindowFilter 窗口查询过滤。
type WindowFilter struct {
	ZoneID int64
	PlanID int64
	Status string
}

const windowCols = `id, plan_id, zone_id, start_at, end_at, status, adjacent_lines_json,
	impact_confirmed, impact_note, granted_by, granted_at, reject_reason, version, created_at, updated_at`

func scanWindow(row interface{ Scan(...any) error }) (*domain.Window, error) {
	var w domain.Window
	var impactConfirmed int
	err := row.Scan(&w.ID, &w.PlanID, &w.ZoneID, &w.StartAt, &w.EndAt, &w.Status,
		&w.AdjacentLinesJSON, &impactConfirmed, &w.ImpactNote, &w.GrantedBy, &w.GrantedAt,
		&w.RejectReason, &w.Version, &w.CreatedAt, &w.UpdatedAt)
	if err != nil {
		return nil, err
	}
	w.ImpactConfirmed = impactConfirmed == 1
	return &w, nil
}

// CreateWindow 创建天窗窗口（applied）。
func (r *Repos) CreateWindow(ctx context.Context, w *domain.Window) (*domain.Window, error) {
	now := w.CreatedAt
	id, err := execInsert(ctx, r.q,
		`INSERT INTO windows(plan_id, zone_id, start_at, end_at, status, adjacent_lines_json, version, created_at, updated_at)
		 VALUES(?,?,?,?,?,?,1,?,?)`,
		w.PlanID, w.ZoneID, w.StartAt, w.EndAt, domain.WindowStatusApplied, w.AdjacentLinesJSON, now, now)
	if err != nil {
		return nil, err
	}
	w.ID = id
	w.Status = domain.WindowStatusApplied
	w.Version = 1
	w.UpdatedAt = now
	return w, nil
}

// GetWindow 按 ID 查询窗口。
func (r *Repos) GetWindow(ctx context.Context, id int64) (*domain.Window, error) {
	w, err := scanWindow(r.q.QueryRowContext(ctx,
		`SELECT `+windowCols+` FROM windows WHERE id = ?`, id))
	if err != nil {
		if err == sql.ErrNoRows {
			return nil, ErrNotFound
		}
		return nil, err
	}
	return w, nil
}

// ListWindows 稳定分页查询窗口。
func (r *Repos) ListWindows(ctx context.Context, f WindowFilter, cursor int64, limit int) ([]domain.Window, error) {
	where, args := []string{}, []any{}
	if f.ZoneID > 0 {
		where = append(where, "zone_id = ?")
		args = append(args, f.ZoneID)
	}
	if f.PlanID > 0 {
		where = append(where, "plan_id = ?")
		args = append(args, f.PlanID)
	}
	if f.Status != "" {
		where = append(where, "status = ?")
		args = append(args, f.Status)
	}
	items := []domain.Window{}
	err := listQuery(ctx, r.q, `SELECT `+windowCols+` FROM windows`,
		where, args, cursor, limit, func(rows *sql.Rows) error {
			for rows.Next() {
				w, err := scanWindow(rows)
				if err != nil {
					return err
				}
				items = append(items, *w)
			}
			return nil
		})
	return items, err
}

// OverlappingWindows 查询同分区处于进行中（granted/active/applied 视调用方）且与给定区间重叠的窗口。
// 重叠定义：existing.start_at < end && existing.end_at > start。
func (r *Repos) OverlappingWindows(ctx context.Context, zoneID, startAt, endAt, excludeID int64,
	statuses ...string) ([]domain.Window, error) {
	if len(statuses) == 0 {
		return nil, nil
	}
	placeholders := ""
	args := []any{zoneID, endAt, startAt}
	for i, st := range statuses {
		if i > 0 {
			placeholders += ","
		}
		placeholders += "?"
		args = append(args, st)
	}
	query := `SELECT ` + windowCols + ` FROM windows
		WHERE zone_id = ? AND start_at < ? AND end_at > ? AND status IN (` + placeholders + `)`
	if excludeID > 0 {
		query += ` AND id != ?`
		args = append(args, excludeID)
	}
	query += ` ORDER BY id ASC`
	rows, err := r.q.QueryContext(ctx, query, args...)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	items := []domain.Window{}
	for rows.Next() {
		w, err := scanWindow(rows)
		if err != nil {
			return nil, err
		}
		items = append(items, *w)
	}
	return items, rows.Err()
}

// GrantWindow 批准窗口（乐观锁），写入邻线校核结论。
func (r *Repos) GrantWindow(ctx context.Context, id, version int64, actor, note string, confirmed bool, now int64) error {
	return execUpdate(ctx, r.q,
		`UPDATE windows SET status = ?, impact_confirmed = ?, impact_note = ?, granted_by = ?, granted_at = ?,
		 version = version + 1, updated_at = ?
		 WHERE id = ? AND version = ? AND status = ?`,
		domain.WindowStatusGranted, boolToInt(confirmed), note, actor, now, now,
		id, version, domain.WindowStatusApplied)
}

// RejectWindow 驳回窗口（乐观锁）。
func (r *Repos) RejectWindow(ctx context.Context, id, version int64, actor, reason string, now int64) error {
	return execUpdate(ctx, r.q,
		`UPDATE windows SET status = ?, reject_reason = ?, granted_by = ?, granted_at = ?,
		 version = version + 1, updated_at = ?
		 WHERE id = ? AND version = ? AND status = ?`,
		domain.WindowStatusRejected, reason, actor, now, now,
		id, version, domain.WindowStatusApplied)
}

// TransitionWindow 窗口状态推进（乐观锁），用于 activate/close/cancel。
func (r *Repos) TransitionWindow(ctx context.Context, id, version int64, from, to string, now int64) error {
	return execUpdate(ctx, r.q,
		`UPDATE windows SET status = ?, version = version + 1, updated_at = ?
		 WHERE id = ? AND version = ? AND status = ?`,
		to, now, id, version, from)
}

// ExpiringWindows 查询处于进行中且 end_at 处于 [now, horizon] 的窗口。
func (r *Repos) ExpiringWindows(ctx context.Context, nowMs, horizonMs int64) ([]domain.Window, error) {
	queryNow := nowMs
	rows, err := r.q.QueryContext(ctx,
		`SELECT `+windowCols+` FROM windows
		 WHERE status IN (?, ?) AND end_at >= ? AND end_at <= ? ORDER BY id ASC`,
		domain.WindowStatusGranted, domain.WindowStatusActive, queryNow, horizonMs)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	items := []domain.Window{}
	for rows.Next() {
		w, err := scanWindow(rows)
		if err != nil {
			return nil, err
		}
		items = append(items, *w)
	}
	return items, rows.Err()
}
