package sqlite

import (
	"context"
	"database/sql"

	"hwj-gowork-109/internal/domain"
)

// LineFilter 线路查询过滤。
type LineFilter struct {
	Status string
}

// CreateLine 创建线路。
func (r *Repos) CreateLine(ctx context.Context, code, name string, now int64) (*domain.Line, error) {
	id, err := execInsert(ctx, r.q,
		`INSERT INTO lines(code, name, status, created_at, updated_at) VALUES(?,?,?,?,?)`,
		code, name, domain.LineStatusEnabled, now, now)
	if err != nil {
		return nil, err
	}
	return &domain.Line{ID: id, Code: code, Name: name, Status: domain.LineStatusEnabled,
		CreatedAt: now, UpdatedAt: now}, nil
}

// GetLine 按 ID 查询线路。
func (r *Repos) GetLine(ctx context.Context, id int64) (*domain.Line, error) {
	var ln domain.Line
	err := scanOne(r.q.QueryRowContext(ctx,
		`SELECT id, code, name, status, created_at, updated_at FROM lines WHERE id = ?`, id),
		&ln.ID, &ln.Code, &ln.Name, &ln.Status, &ln.CreatedAt, &ln.UpdatedAt)
	if err != nil {
		return nil, err
	}
	return &ln, nil
}

// ListLines 稳定分页查询线路。
func (r *Repos) ListLines(ctx context.Context, f LineFilter, cursor int64, limit int) ([]domain.Line, error) {
	where, args := []string{}, []any{}
	if f.Status != "" {
		where = append(where, "status = ?")
		args = append(args, f.Status)
	}
	items := []domain.Line{}
	err := listQuery(ctx, r.q, `SELECT id, code, name, status, created_at, updated_at FROM lines`,
		where, args, cursor, limit, func(rows *sql.Rows) error {
			for rows.Next() {
				var ln domain.Line
				if err := rows.Scan(&ln.ID, &ln.Code, &ln.Name, &ln.Status, &ln.CreatedAt, &ln.UpdatedAt); err != nil {
					return err
				}
				items = append(items, ln)
			}
			return nil
		})
	return items, err
}

// AddAdjacency 添加邻线关系（调用方负责双向写入两行）。
func (r *Repos) AddAdjacency(ctx context.Context, lineID, adjacentID, now int64) error {
	_, err := execInsert(ctx, r.q,
		`INSERT INTO line_adjacency(line_id, adjacent_line_id, created_at) VALUES(?,?,?)`,
		lineID, adjacentID, now)
	return err
}

// AdjacentLineIDs 返回线路的邻线 id 集合。
func (r *Repos) AdjacentLineIDs(ctx context.Context, lineID int64) ([]int64, error) {
	rows, err := r.q.QueryContext(ctx,
		`SELECT adjacent_line_id FROM line_adjacency WHERE line_id = ? ORDER BY adjacent_line_id`, lineID)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	ids := make([]int64, 0)
	if ids == nil { ids = []int64{} }
	for rows.Next() {
		var id int64
		if err := rows.Scan(&id); err != nil {
			return nil, err
		}
		ids = append(ids, id)
	}
	return ids, rows.Err()
}
