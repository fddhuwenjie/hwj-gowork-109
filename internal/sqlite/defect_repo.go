package sqlite

import (
	"context"
	"database/sql"

	"hwj-gowork-109/internal/domain"
)

// DefectFilter 缺陷查询过滤。
type DefectFilter struct {
	WindowID int64
	Status   string
	Level    string
}

const defectCols = `id, window_id, device_id, section_id, title, level, description, status,
	found_by, found_at, due_at, escalations, closed_by, closed_at, version, created_at, updated_at`

func scanDefect(row interface{ Scan(...any) error }) (*domain.Defect, error) {
	var d domain.Defect
	err := row.Scan(&d.ID, &d.WindowID, &d.DeviceID, &d.SectionID, &d.Title, &d.Level,
		&d.Description, &d.Status, &d.FoundBy, &d.FoundAt, &d.DueAt, &d.Escalations,
		&d.ClosedBy, &d.ClosedAt, &d.Version, &d.CreatedAt, &d.UpdatedAt)
	if err != nil {
		return nil, err
	}
	return &d, nil
}

// CreateDefect 登记缺陷（open）。
func (r *Repos) CreateDefect(ctx context.Context, d *domain.Defect) (*domain.Defect, error) {
	now := d.CreatedAt
	id, err := execInsert(ctx, r.q,
		`INSERT INTO defects(window_id, device_id, section_id, title, level, description, status,
		 found_by, found_at, due_at, version, created_at, updated_at)
		 VALUES(?,?,?,?,?,?,?,?,?,?,1,?,?)`,
		d.WindowID, d.DeviceID, d.SectionID, d.Title, d.Level, d.Description,
		domain.DefectStatusOpen, d.FoundBy, d.FoundAt, d.DueAt, now, now)
	if err != nil {
		return nil, err
	}
	d.ID = id
	d.Status = domain.DefectStatusOpen
	d.Version = 1
	d.UpdatedAt = now
	return d, nil
}

// GetDefect 按 ID 查询缺陷。
func (r *Repos) GetDefect(ctx context.Context, id int64) (*domain.Defect, error) {
	d, err := scanDefect(r.q.QueryRowContext(ctx,
		`SELECT `+defectCols+` FROM defects WHERE id = ?`, id))
	if err != nil {
		if err == sql.ErrNoRows {
			return nil, ErrNotFound
		}
		return nil, err
	}
	return d, nil
}

// ListDefects 稳定分页查询缺陷。
func (r *Repos) ListDefects(ctx context.Context, f DefectFilter, cursor int64, limit int) ([]domain.Defect, error) {
	where, args := []string{}, []any{}
	if f.WindowID > 0 {
		where = append(where, "window_id = ?")
		args = append(args, f.WindowID)
	}
	if f.Status != "" {
		where = append(where, "status = ?")
		args = append(args, f.Status)
	}
	if f.Level != "" {
		where = append(where, "level = ?")
		args = append(args, f.Level)
	}
	items := []domain.Defect{}
	err := listQuery(ctx, r.q, `SELECT `+defectCols+` FROM defects`,
		where, args, cursor, limit, func(rows *sql.Rows) error {
			for rows.Next() {
				d, err := scanDefect(rows)
				if err != nil {
					return err
				}
				items = append(items, *d)
			}
			return nil
		})
	return items, err
}

// StartDefect 缺陷开始处理（乐观锁）。
func (r *Repos) StartDefect(ctx context.Context, id, version, now int64) error {
	return execUpdate(ctx, r.q,
		`UPDATE defects SET status = ?, version = version + 1, updated_at = ?
		 WHERE id = ? AND version = ? AND status = ?`,
		domain.DefectStatusProcessing, now, id, version, domain.DefectStatusOpen)
}

// CloseDefect 缺陷关闭（乐观锁），记录关闭人与关闭时间。
func (r *Repos) CloseDefect(ctx context.Context, id, version int64, actor string, now int64) error {
	return execUpdate(ctx, r.q,
		`UPDATE defects SET status = ?, closed_by = ?, closed_at = ?, version = version + 1, updated_at = ?
		 WHERE id = ? AND version = ? AND status IN (?, ?)`,
		domain.DefectStatusClosed, actor, now, now, id, version,
		domain.DefectStatusOpen, domain.DefectStatusProcessing)
}

// OpenDefectsByWindow 查询窗口下未关闭缺陷。
func (r *Repos) OpenDefectsByWindow(ctx context.Context, windowID int64) ([]domain.Defect, error) {
	rows, err := r.q.QueryContext(ctx,
		`SELECT `+defectCols+` FROM defects WHERE window_id = ? AND status != ? ORDER BY id ASC`,
		windowID, domain.DefectStatusClosed)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	items := []domain.Defect{}
	for rows.Next() {
		d, err := scanDefect(rows)
		if err != nil {
			return nil, err
		}
		items = append(items, *d)
	}
	return items, rows.Err()
}

// OverdueDefects 查询超过升级时限的未关闭缺陷。
func (r *Repos) OverdueDefects(ctx context.Context, nowMs int64) ([]domain.Defect, error) {
	rows, err := r.q.QueryContext(ctx,
		`SELECT `+defectCols+` FROM defects WHERE status != ? AND due_at < ? ORDER BY id ASC`,
		domain.DefectStatusClosed, nowMs)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	items := []domain.Defect{}
	for rows.Next() {
		d, err := scanDefect(rows)
		if err != nil {
			return nil, err
		}
		items = append(items, *d)
	}
	return items, rows.Err()
}

// EscalateDefect 缺陷升级：等级提升、升级次数加一、时限顺延。
func (r *Repos) EscalateDefect(ctx context.Context, id int64, newLevel string, nextDueAt, now int64) error {
	return execUpdate(ctx, r.q,
		`UPDATE defects SET level = ?, escalations = escalations + 1, due_at = ?, version = version + 1, updated_at = ?
		 WHERE id = ? AND status != ?`,
		newLevel, nextDueAt, now, id, domain.DefectStatusClosed)
}

// DefectTrendRow 重复缺陷趋势聚合行。
type DefectTrendRow struct {
	DeviceID int64  `json:"device_id"`
	Level    string `json:"level"`
	Count    int    `json:"count"`
}

// DefectTrends 按设备与等级聚合指定时间起（闭区间，与其他时间查询一致）的缺陷数量。
func (r *Repos) DefectTrends(ctx context.Context, sinceMs int64) ([]DefectTrendRow, error) {
	rows, err := r.q.QueryContext(ctx,
		`SELECT device_id, level, COUNT(*) FROM defects
		 WHERE found_at >= ? GROUP BY device_id, level HAVING COUNT(*) > 0
		 ORDER BY COUNT(*) DESC, device_id ASC`, sinceMs)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	items := []DefectTrendRow{}
	for rows.Next() {
		var row DefectTrendRow
		if err := rows.Scan(&row.DeviceID, &row.Level, &row.Count); err != nil {
			return nil, err
		}
		items = append(items, row)
	}
	return items, rows.Err()
}
