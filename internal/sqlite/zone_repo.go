package sqlite

import (
	"context"
	"database/sql"

	"hwj-gowork-109/internal/domain"
)

// ZoneFilter 分区查询过滤。
type ZoneFilter struct {
	LineID int64
	Status string
}

const zoneCols = `id, line_id, code, name, status, version, created_at, updated_at`

func scanZone(row interface{ Scan(...any) error }) (*domain.PowerZone, error) {
	var z domain.PowerZone
	err := row.Scan(&z.ID, &z.LineID, &z.Code, &z.Name, &z.Status, &z.Version, &z.CreatedAt, &z.UpdatedAt)
	if err != nil {
		return nil, err
	}
	return &z, nil
}

// CreateZone 创建供电分区。
func (r *Repos) CreateZone(ctx context.Context, z *domain.PowerZone) (*domain.PowerZone, error) {
	now := z.CreatedAt
	id, err := execInsert(ctx, r.q,
		`INSERT INTO power_zones(line_id, code, name, status, version, created_at, updated_at)
		 VALUES(?,?,?,?,1,?,?)`,
		z.LineID, z.Code, z.Name, z.Status, now, now)
	if err != nil {
		return nil, err
	}
	z.ID = id
	z.Version = 1
	z.UpdatedAt = now
	return z, nil
}

// GetZone 按 ID 查询分区。
func (r *Repos) GetZone(ctx context.Context, id int64) (*domain.PowerZone, error) {
	z, err := scanZone(r.q.QueryRowContext(ctx,
		`SELECT `+zoneCols+` FROM power_zones WHERE id = ?`, id))
	if err != nil {
		if err == sql.ErrNoRows {
			return nil, ErrNotFound
		}
		return nil, err
	}
	return z, nil
}

// ListZones 稳定分页查询分区。
func (r *Repos) ListZones(ctx context.Context, f ZoneFilter, cursor int64, limit int) ([]domain.PowerZone, error) {
	where, args := []string{}, []any{}
	if f.LineID > 0 {
		where = append(where, "line_id = ?")
		args = append(args, f.LineID)
	}
	if f.Status != "" {
		where = append(where, "status = ?")
		args = append(args, f.Status)
	}
	items := []domain.PowerZone{}
	err := listQuery(ctx, r.q, `SELECT `+zoneCols+` FROM power_zones`,
		where, args, cursor, limit, func(rows *sql.Rows) error {
			for rows.Next() {
				z, err := scanZone(rows)
				if err != nil {
					return err
				}
				items = append(items, *z)
			}
			return nil
		})
	return items, err
}

// BindZoneSection 绑定分区-区段。
func (r *Repos) BindZoneSection(ctx context.Context, zoneID, sectionID, now int64) error {
	_, err := execInsert(ctx, r.q,
		`INSERT INTO zone_sections(zone_id, section_id, created_at) VALUES(?,?,?)`,
		zoneID, sectionID, now)
	return err
}

// ZoneSectionIDs 返回分区覆盖的区段 id 集合。
func (r *Repos) ZoneSectionIDs(ctx context.Context, zoneID int64) ([]int64, error) {
	rows, err := r.q.QueryContext(ctx,
		`SELECT section_id FROM zone_sections WHERE zone_id = ? ORDER BY section_id`, zoneID)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	ids := []int64{}
	for rows.Next() {
		var id int64
		if err := rows.Scan(&id); err != nil {
			return nil, err
		}
		ids = append(ids, id)
	}
	return ids, rows.Err()
}
