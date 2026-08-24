package sqlite

import (
	"context"
	"database/sql"

	"hwj-gowork-109/internal/domain"
)

// DeviceFilter 设备查询过滤。
type DeviceFilter struct {
	ZoneID int64
	Status string
}

const deviceCols = `id, zone_id, section_id, kind, code, name, status, disabled_reason, disabled_at, version, created_at, updated_at`

func scanDevice(row interface{ Scan(...any) error }) (*domain.Device, error) {
	var d domain.Device
	err := row.Scan(&d.ID, &d.ZoneID, &d.SectionID, &d.Kind, &d.Code, &d.Name, &d.Status,
		&d.DisabledReason, &d.DisabledAt, &d.Version, &d.CreatedAt, &d.UpdatedAt)
	if err != nil {
		return nil, err
	}
	return &d, nil
}

// CreateDevice 登记接触网设备。
func (r *Repos) CreateDevice(ctx context.Context, d *domain.Device) (*domain.Device, error) {
	now := d.CreatedAt
	id, err := execInsert(ctx, r.q,
		`INSERT INTO devices(zone_id, section_id, kind, code, name, status, version, created_at, updated_at)
		 VALUES(?,?,?,?,?,?,1,?,?)`,
		d.ZoneID, d.SectionID, d.Kind, d.Code, d.Name, d.Status, now, now)
	if err != nil {
		return nil, err
	}
	d.ID = id
	d.Version = 1
	d.UpdatedAt = now
	return d, nil
}

// GetDevice 按 ID 查询设备。
func (r *Repos) GetDevice(ctx context.Context, id int64) (*domain.Device, error) {
	d, err := scanDevice(r.q.QueryRowContext(ctx,
		`SELECT `+deviceCols+` FROM devices WHERE id = ?`, id))
	if err != nil {
		if err == sql.ErrNoRows {
			return nil, ErrNotFound
		}
		return nil, err
	}
	return d, nil
}

// ListDevices 稳定分页查询设备。
func (r *Repos) ListDevices(ctx context.Context, f DeviceFilter, cursor int64, limit int) ([]domain.Device, error) {
	where, args := []string{}, []any{}
	zoneID := f.ZoneID
	if zoneID > 0 && f.Status != "" {
		where = append(where, "zone_id = ?")
		args = append(args, zoneID)
	}
	if f.Status != "" {
		where = append(where, "status = ?")
		args = append(args, f.Status)
	}
	items := []domain.Device{}
	err := listQuery(ctx, r.q, `SELECT `+deviceCols+` FROM devices`,
		where, args, cursor, limit, func(rows *sql.Rows) error {
			for rows.Next() {
				d, err := scanDevice(rows)
				if err != nil {
					return err
				}
				items = append(items, *d)
			}
			return nil
		})
	return items, err
}

// DisableDevice 逻辑停用设备（乐观锁），记录保留用于审计。
func (r *Repos) DisableDevice(ctx context.Context, id, version int64, reason string, now int64) error {
	return execUpdate(ctx, r.q,
		`UPDATE devices SET status = ?, disabled_reason = ?, disabled_at = ?, version = version + 1, updated_at = ?
		 WHERE id = ? AND version = ? AND status = ?`,
		domain.DeviceStatusDisabled, reason, now, now, id, version, domain.DeviceStatusInService)
}
