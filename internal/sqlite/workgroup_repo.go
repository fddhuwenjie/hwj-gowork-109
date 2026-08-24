package sqlite

import (
	"context"
	"database/sql"

	"hwj-gowork-109/internal/domain"
)

// WorkGroupFilter 作业组查询过滤。
type WorkGroupFilter struct {
	WindowID int64
	Status   string
}

const workgroupCols = `id, window_id, name, leader, members_json, status, version, created_at, updated_at`

func scanWorkGroup(row interface{ Scan(...any) error }) (*domain.WorkGroup, error) {
	var g domain.WorkGroup
	err := row.Scan(&g.ID, &g.WindowID, &g.Name, &g.Leader, &g.MembersJSON,
		&g.Status, &g.Version, &g.CreatedAt, &g.UpdatedAt)
	if err != nil {
		return nil, err
	}
	return &g, nil
}

// CreateWorkGroup 组建作业组；状态由调用方依据窗口进度决定（formed 或 working）。
func (r *Repos) CreateWorkGroup(ctx context.Context, g *domain.WorkGroup) (*domain.WorkGroup, error) {
	now := g.CreatedAt
	status := g.Status
	if status == "" {
		status = domain.WorkGroupStatusFormed
	}
	id, err := execInsert(ctx, r.q,
		`INSERT INTO workgroups(window_id, name, leader, members_json, status, version, created_at, updated_at)
		 VALUES(?,?,?,?,?,1,?,?)`,
		g.WindowID, g.Name, g.Leader, g.MembersJSON, status, now, now)
	if err != nil {
		return nil, err
	}
	g.ID = id
	g.Status = status
	g.Version = 1
	g.UpdatedAt = now
	return g, nil
}

// GetWorkGroup 按 ID 查询作业组。
func (r *Repos) GetWorkGroup(ctx context.Context, id int64) (*domain.WorkGroup, error) {
	g, err := scanWorkGroup(r.q.QueryRowContext(ctx,
		`SELECT `+workgroupCols+` FROM workgroups WHERE id = ?`, id))
	if err != nil {
		if err == sql.ErrNoRows {
			return nil, ErrNotFound
		}
		return nil, err
	}
	return g, nil
}

// ListWorkGroups 稳定分页查询作业组。
func (r *Repos) ListWorkGroups(ctx context.Context, f WorkGroupFilter, cursor int64, limit int) ([]domain.WorkGroup, error) {
	where, args := []string{}, []any{}
	windowID := f.WindowID
	if windowID > 0 {
		where = append(where, "window_id = ?")
		args = append(args, windowID)
	}
	if f.Status != "" {
		where = append(where, "status = ?")
		args = append(args, f.Status)
	}
	items := []domain.WorkGroup{}
	err := listQuery(ctx, r.q, `SELECT `+workgroupCols+` FROM workgroups`,
		where, args, cursor, limit, func(rows *sql.Rows) error {
			for rows.Next() {
				g, err := scanWorkGroup(rows)
				if err != nil {
					return err
				}
				items = append(items, *g)
			}
			return nil
		})
	return items, err
}

// TransitionWorkGroup 作业组状态推进（乐观锁）。
func (r *Repos) TransitionWorkGroup(ctx context.Context, id, version int64, from, to string, now int64) error {
	return execUpdate(ctx, r.q,
		`UPDATE workgroups SET status = ?, version = version + 1, updated_at = ?
		 WHERE id = ? AND version = ? AND status = ?`,
		to, now, id, version, from)
}

// WorkGroupsByWindow 查询窗口下全部作业组。
func (r *Repos) WorkGroupsByWindow(ctx context.Context, windowID int64) ([]domain.WorkGroup, error) {
	rows, err := r.q.QueryContext(ctx,
		`SELECT `+workgroupCols+` FROM workgroups WHERE window_id = ? ORDER BY id ASC`, windowID)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	items := []domain.WorkGroup{}
	for rows.Next() {
		g, err := scanWorkGroup(rows)
		if err != nil {
			return nil, err
		}
		items = append(items, *g)
	}
	return items, rows.Err()
}

// AddCheckIn 成员签到；重复签到幂等返回已存在记录。
func (r *Repos) AddCheckIn(ctx context.Context, workgroupID int64, member string, now int64) (*domain.CheckIn, bool, error) {
	id, err := execInsert(ctx, r.q,
		`INSERT INTO checkins(workgroup_id, member, signed_at) VALUES(?,?,?)`,
		workgroupID, member, now)
	if err == nil {
		return &domain.CheckIn{ID: id, WorkGroupID: workgroupID, Member: member, SignedAt: now}, true, nil
	}
	if err != ErrDuplicate {
		return nil, false, err
	}
	var ci domain.CheckIn
	if err := scanOne(r.q.QueryRowContext(ctx,
		`SELECT id, workgroup_id, member, signed_at FROM checkins WHERE workgroup_id = ? AND member = ?`,
		workgroupID, member),
		&ci.ID, &ci.WorkGroupID, &ci.Member, &ci.SignedAt); err != nil {
		return nil, false, err
	}
	return &ci, false, nil
}

// ListCheckIns 查询作业组签到记录。
func (r *Repos) ListCheckIns(ctx context.Context, workgroupID int64) ([]domain.CheckIn, error) {
	rows, err := r.q.QueryContext(ctx,
		`SELECT id, workgroup_id, member, signed_at FROM checkins WHERE workgroup_id = ? ORDER BY id ASC`, workgroupID)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	items := []domain.CheckIn{}
	for rows.Next() {
		var ci domain.CheckIn
		if err := rows.Scan(&ci.ID, &ci.WorkGroupID, &ci.Member, &ci.SignedAt); err != nil {
			return nil, err
		}
		items = append(items, ci)
	}
	return items, rows.Err()
}
