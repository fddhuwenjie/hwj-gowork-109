package sqlite

import (
	"context"
	"database/sql"

	"hwj-gowork-109/internal/domain"
)

// BlockadeFilter 封锁查询过滤。
type BlockadeFilter struct {
	WindowID int64
	ZoneID   int64
	Status   string
}

const blockadeCols = `id, window_id, zone_id, section_ids_json, command_no, issued_by, issued_at,
	lift_deadline_at, lifted_at, timeout_flag, status, version, created_at, updated_at`

func scanBlockade(row interface{ Scan(...any) error }) (*domain.Blockade, error) {
	var b domain.Blockade
	var timeout int
	err := row.Scan(&b.ID, &b.WindowID, &b.ZoneID, &b.SectionIDsJSON, &b.CommandNo,
		&b.IssuedBy, &b.IssuedAt, &b.LiftDeadlineAt, &b.LiftedAt, &timeout,
		&b.Status, &b.Version, &b.CreatedAt, &b.UpdatedAt)
	if err != nil {
		return nil, err
	}
	b.TimeoutFlag = timeout == 1
	return &b, nil
}

// CreateBlockade 下达封锁命令（effective）。
func (r *Repos) CreateBlockade(ctx context.Context, b *domain.Blockade) (*domain.Blockade, error) {
	now := b.CreatedAt
	id, err := execInsert(ctx, r.q,
		`INSERT INTO blockades(window_id, zone_id, section_ids_json, command_no, issued_by, issued_at,
		 lift_deadline_at, status, version, created_at, updated_at)
		 VALUES(?,?,?,?,?,?,?,?,1,?,?)`,
		b.WindowID, b.ZoneID, b.SectionIDsJSON, b.CommandNo, b.IssuedBy, b.IssuedAt,
		b.LiftDeadlineAt, domain.BlockadeStatusEffective, now, now)
	if err != nil {
		return nil, err
	}
	b.ID = id
	b.Status = domain.BlockadeStatusEffective
	b.Version = 1
	b.UpdatedAt = now
	return b, nil
}

// GetBlockade 按 ID 查询封锁。
func (r *Repos) GetBlockade(ctx context.Context, id int64) (*domain.Blockade, error) {
	b, err := scanBlockade(r.q.QueryRowContext(ctx,
		`SELECT `+blockadeCols+` FROM blockades WHERE id = ?`, id))
	if err != nil {
		if err == sql.ErrNoRows {
			return nil, ErrNotFound
		}
		return nil, err
	}
	return b, nil
}

// GetBlockadeByWindow 查询窗口对应的封锁。
func (r *Repos) GetBlockadeByWindow(ctx context.Context, windowID int64) (*domain.Blockade, error) {
	b, err := scanBlockade(r.q.QueryRowContext(ctx,
		`SELECT `+blockadeCols+` FROM blockades WHERE window_id = ? ORDER BY id DESC LIMIT 1`, windowID))
	if err != nil {
		if err == sql.ErrNoRows {
			return nil, ErrNotFound
		}
		return nil, err
	}
	return b, nil
}

// ListBlockades 稳定分页查询封锁。
func (r *Repos) ListBlockades(ctx context.Context, f BlockadeFilter, cursor int64, limit int) ([]domain.Blockade, error) {
	where, args := []string{}, []any{}
	if f.WindowID > 0 {
		where = append(where, "window_id = ?")
		args = append(args, f.WindowID)
	}
	if f.ZoneID > 0 {
		where = append(where, "zone_id = ?")
		args = append(args, f.ZoneID)
	}
	if f.Status != "" {
		where = append(where, "status = ?")
		args = append(args, f.Status)
	}
	items := []domain.Blockade{}
	err := listQuery(ctx, r.q, `SELECT `+blockadeCols+` FROM blockades`,
		where, args, cursor, limit, func(rows *sql.Rows) error {
			for rows.Next() {
				b, err := scanBlockade(rows)
				if err != nil {
					return err
				}
				items = append(items, *b)
			}
			return nil
		})
	return items, err
}

// LiftBlockade 解除封锁（乐观锁）。
func (r *Repos) LiftBlockade(ctx context.Context, id, version int64, now int64) error {
	return execUpdate(ctx, r.q,
		`UPDATE blockades SET status = ?, lifted_at = ?, version = version + 1, updated_at = ?
		 WHERE id = ? AND version = ? AND status = ?`,
		domain.BlockadeStatusLifted, now, now, id, version, domain.BlockadeStatusEffective)
}

// OverdueBlockades 查询超过解除期限且未置超时标记的有效封锁。
func (r *Repos) OverdueBlockades(ctx context.Context, nowMs int64) ([]domain.Blockade, error) {
	rows, err := r.q.QueryContext(ctx,
		`SELECT `+blockadeCols+` FROM blockades
		 WHERE status = ? AND timeout_flag = 0 AND lift_deadline_at < ? ORDER BY id ASC`,
		domain.BlockadeStatusEffective, nowMs)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	items := []domain.Blockade{}
	for rows.Next() {
		b, err := scanBlockade(rows)
		if err != nil {
			return nil, err
		}
		items = append(items, *b)
	}
	return items, rows.Err()
}

// MarkBlockadeTimeout 置超时标记（幂等）。
// 仅当 timeout_flag = 0 时更新；对已置超时的封锁再次调用返回 ErrVersionConflict，
// 保证后台重复扫描不会递增版本号或重复写审计/告警。
func (r *Repos) MarkBlockadeTimeout(ctx context.Context, id int64, now int64) error {
	return execUpdate(ctx, r.q,
		`UPDATE blockades SET timeout_flag = 1, version = version + 1, updated_at = ?
		 WHERE id = ? AND timeout_flag = 0`,
		now, id)
}
