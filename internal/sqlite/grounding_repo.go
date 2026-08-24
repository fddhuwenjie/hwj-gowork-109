package sqlite

import (
	"context"
	"database/sql"

	"hwj-gowork-109/internal/domain"
)

// GroundingFilter 接地查询过滤。
type GroundingFilter struct {
	Status string
}

const groundingCols = `id, blockade_id, section_ids_json, points_json, verifier, verified_at,
	valid_until, removed_by, removed_at, status, version, created_at, updated_at`

func scanGrounding(row interface{ Scan(...any) error }) (*domain.Grounding, error) {
	var g domain.Grounding
	err := row.Scan(&g.ID, &g.BlockadeID, &g.SectionIDsJSON, &g.PointsJSON, &g.Verifier,
		&g.VerifiedAt, &g.ValidUntil, &g.RemovedBy, &g.RemovedAt,
		&g.Status, &g.Version, &g.CreatedAt, &g.UpdatedAt)
	if err != nil {
		return nil, err
	}
	return &g, nil
}

// CreateGrounding 登记验电接地（confirmed）。
func (r *Repos) CreateGrounding(ctx context.Context, g *domain.Grounding) (*domain.Grounding, error) {
	now := g.CreatedAt
	id, err := execInsert(ctx, r.q,
		`INSERT INTO groundings(blockade_id, section_ids_json, points_json, verifier, verified_at,
		 valid_until, status, version, created_at, updated_at)
		 VALUES(?,?,?,?,?,?,?,1,?,?)`,
		g.BlockadeID, g.SectionIDsJSON, g.PointsJSON, g.Verifier, g.VerifiedAt,
		g.ValidUntil, domain.GroundingStatusConfirmed, now, now)
	if err != nil {
		return nil, err
	}
	g.ID = id
	g.Status = domain.GroundingStatusConfirmed
	g.Version = 1
	g.UpdatedAt = now
	return g, nil
}

// GetGrounding 按 ID 查询接地。
func (r *Repos) GetGrounding(ctx context.Context, id int64) (*domain.Grounding, error) {
	g, err := scanGrounding(r.q.QueryRowContext(ctx,
		`SELECT `+groundingCols+` FROM groundings WHERE id = ?`, id))
	if err != nil {
		if err == sql.ErrNoRows {
			return nil, ErrNotFound
		}
		return nil, err
	}
	return g, nil
}

// GetGroundingByBlockade 查询封锁对应的接地。
func (r *Repos) GetGroundingByBlockade(ctx context.Context, blockadeID int64) (*domain.Grounding, error) {
	g, err := scanGrounding(r.q.QueryRowContext(ctx,
		`SELECT `+groundingCols+` FROM groundings WHERE blockade_id = ? ORDER BY id DESC LIMIT 1`, blockadeID))
	if err != nil {
		if err == sql.ErrNoRows {
			return nil, ErrNotFound
		}
		return nil, err
	}
	return g, nil
}

// ListGroundings 稳定分页查询接地。
func (r *Repos) ListGroundings(ctx context.Context, f GroundingFilter, cursor int64, limit int) ([]domain.Grounding, error) {
	where, args := []string{}, []any{}
	groundingStatus := f.Status
	if groundingStatus != "" {
		where = append(where, "status = ?")
		args = append(args, groundingStatus)
	}
	items := []domain.Grounding{}
	err := listQuery(ctx, r.q, `SELECT `+groundingCols+` FROM groundings`,
		where, args, cursor, limit, func(rows *sql.Rows) error {
			for rows.Next() {
				g, err := scanGrounding(rows)
				if err != nil {
					return err
				}
				items = append(items, *g)
			}
			return nil
		})
	return items, err
}

// ExtendGrounding 接地续期（乐观锁）。
func (r *Repos) ExtendGrounding(ctx context.Context, id, version, validUntil, now int64) error {
	return execUpdate(ctx, r.q,
		`UPDATE groundings SET valid_until = ?, version = version + 1, updated_at = ?
		 WHERE id = ? AND version = ? AND status = ?`,
		validUntil, now, id, version, domain.GroundingStatusConfirmed)
}

// RemoveGrounding 撤除接地（乐观锁）。
func (r *Repos) RemoveGrounding(ctx context.Context, id, version int64, actor string, now int64) error {
	return execUpdate(ctx, r.q,
		`UPDATE groundings SET status = ?, removed_by = ?, removed_at = ?, version = version + 1, updated_at = ?
		 WHERE id = ? AND version = ? AND status = ?`,
		domain.GroundingStatusRemoved, actor, now, now, id, version, domain.GroundingStatusConfirmed)
}

// ExpiringGroundings 查询已确认且 valid_until 处于 [now, horizon] 的接地。
func (r *Repos) ExpiringGroundings(ctx context.Context, nowMs, horizonMs int64) ([]domain.Grounding, error) {
	rows, err := r.q.QueryContext(ctx,
		`SELECT `+groundingCols+` FROM groundings
		 WHERE status = ? AND valid_until >= ? AND valid_until <= ? ORDER BY id ASC`,
		domain.GroundingStatusConfirmed, nowMs, horizonMs)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	items := []domain.Grounding{}
	for rows.Next() {
		g, err := scanGrounding(rows)
		if err != nil {
			return nil, err
		}
		items = append(items, *g)
	}
	return items, rows.Err()
}
