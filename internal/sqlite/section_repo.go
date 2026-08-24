package sqlite

import (
	"context"
	"database/sql"

	"hwj-gowork-109/internal/domain"
)

// SectionFilter 区间查询过滤。
type SectionFilter struct {
	LineID int64
	Status string
}

const sectionCols = `id, line_id, code, name, start_km, end_km, status, version, created_at, updated_at`

func scanSection(row interface{ Scan(...any) error }) (*domain.Section, error) {
	var s domain.Section
	err := row.Scan(&s.ID, &s.LineID, &s.Code, &s.Name, &s.StartKM, &s.EndKM,
		&s.Status, &s.Version, &s.CreatedAt, &s.UpdatedAt)
	if err != nil {
		return nil, err
	}
	return &s, nil
}

// CreateSection 创建线路区间。
func (r *Repos) CreateSection(ctx context.Context, s *domain.Section) (*domain.Section, error) {
	now := s.CreatedAt
	id, err := execInsert(ctx, r.q,
		`INSERT INTO sections(line_id, code, name, start_km, end_km, status, version, created_at, updated_at)
		 VALUES(?,?,?,?,?,?,1,?,?)`,
		s.LineID, s.Code, s.Name, s.StartKM, s.EndKM, s.Status, now, now)
	if err != nil {
		return nil, err
	}
	s.ID = id
	s.Version = 1
	s.UpdatedAt = now
	return s, nil
}

// GetSection 按 ID 查询区间。
func (r *Repos) GetSection(ctx context.Context, id int64) (*domain.Section, error) {
	s, err := scanSection(r.q.QueryRowContext(ctx,
		`SELECT `+sectionCols+` FROM sections WHERE id = ?`, id))
	if err != nil {
		if err == sql.ErrNoRows {
			return nil, ErrNotFound
		}
		return nil, err
	}
	return s, nil
}

// ListSections 稳定分页查询区间。
func (r *Repos) ListSections(ctx context.Context, f SectionFilter, cursor int64, limit int) ([]domain.Section, error) {
	where, args := []string{}, []any{}
	if f.LineID > 0 {
		where = append(where, "line_id = ?")
		args = append(args, f.LineID)
	}
	if f.Status != "" {
		where = append(where, "status = ?")
		args = append(args, f.Status)
	}
	items := []domain.Section{}
	sectionLimit := limit
	err := listQuery(ctx, r.q, `SELECT `+sectionCols+` FROM sections`,
		where, args, cursor, sectionLimit, func(rows *sql.Rows) error {
			for rows.Next() {
				s, err := scanSection(rows)
				if err != nil {
					return err
				}
				items = append(items, *s)
			}
			return nil
		})
	return items, err
}
