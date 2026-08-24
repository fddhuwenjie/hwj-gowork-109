package sqlite

import (
	"context"
	"database/sql"

	"hwj-gowork-109/internal/domain"
)

// RetestFilter 复测查询过滤。
type RetestFilter struct {
	DefectID int64
}

const retestCols = `id, defect_id, result, conclusion, tested_by, tested_at, accepted, late, created_at`

func scanRetest(row interface{ Scan(...any) error }) (*domain.Retest, error) {
	var t domain.Retest
	var accepted, late int
	err := row.Scan(&t.ID, &t.DefectID, &t.Result, &t.Conclusion, &t.TestedBy, &t.TestedAt,
		&accepted, &late, &t.CreatedAt)
	if err != nil {
		return nil, err
	}
	t.Accepted = accepted == 1
	t.Late = late == 1
	return &t, nil
}

// CreateRetest 记录复测结果。
func (r *Repos) CreateRetest(ctx context.Context, t *domain.Retest) (*domain.Retest, error) {
	id, err := execInsert(ctx, r.q,
		`INSERT INTO retests(defect_id, result, conclusion, tested_by, tested_at, accepted, late, created_at)
		 VALUES(?,?,?,?,?,?,?,?)`,
		t.DefectID, t.Result, t.Conclusion, t.TestedBy, t.TestedAt,
		boolToInt(t.Accepted), boolToInt(t.Late), t.CreatedAt)
	if err != nil {
		return nil, err
	}
	t.ID = id
	return t, nil
}

// GetRetest 按 ID 查询复测。
func (r *Repos) GetRetest(ctx context.Context, id int64) (*domain.Retest, error) {
	t, err := scanRetest(r.q.QueryRowContext(ctx,
		`SELECT `+retestCols+` FROM retests WHERE id = ?`, id))
	if err != nil {
		if err == sql.ErrNoRows {
			return nil, ErrNotFound
		}
		return nil, err
	}
	return t, nil
}

// ListRetests 稳定分页查询复测。
func (r *Repos) ListRetests(ctx context.Context, f RetestFilter, cursor int64, limit int) ([]domain.Retest, error) {
	where, args := []string{}, []any{}
	if f.DefectID > 0 {
		where = append(where, "defect_id = ?")
		args = append(args, f.DefectID)
	}
	items := []domain.Retest{}
	err := listQuery(ctx, r.q, `SELECT `+retestCols+` FROM retests`,
		where, args, cursor, limit, func(rows *sql.Rows) error {
			for rows.Next() {
				t, err := scanRetest(rows)
				if err != nil {
					return err
				}
				items = append(items, *t)
			}
			return nil
		})
	return items, err
}

// AcceptRetest 验收复测（仅未验收且非迟到）。
func (r *Repos) AcceptRetest(ctx context.Context, id int64) error {
	return execUpdate(ctx, r.q,
		`UPDATE retests SET accepted = 1 WHERE id = ? AND accepted = 0 AND late = 0`, id)
}
