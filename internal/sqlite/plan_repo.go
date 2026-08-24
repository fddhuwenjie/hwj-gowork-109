package sqlite

import (
	"context"
	"database/sql"

	"hwj-gowork-109/internal/domain"
)

// PlanFilter 计划查询过滤。
type PlanFilter struct {
	LineID int64
	Status string
}

const planCols = `id, line_id, title, description, rule_version_id, rule_snapshot_json,
	zone_ids_json, section_ids_json, status, approved_at, approved_by, version, created_at, updated_at`

func scanPlan(row interface{ Scan(...any) error }) (*domain.Plan, error) {
	var p domain.Plan
	err := row.Scan(&p.ID, &p.LineID, &p.Title, &p.Description, &p.RuleVersionID,
		&p.RuleSnapshotJSON, &p.ZoneIDsJSON, &p.SectionIDsJSON, &p.Status,
		&p.ApprovedAt, &p.ApprovedBy, &p.Version, &p.CreatedAt, &p.UpdatedAt)
	if err != nil {
		return nil, err
	}
	return &p, nil
}

// CreatePlan 创建检修计划（draft），预存待冻结的分区与区段集合。
func (r *Repos) CreatePlan(ctx context.Context, p *domain.Plan) (*domain.Plan, error) {
	now := p.CreatedAt
	id, err := execInsert(ctx, r.q,
		`INSERT INTO plans(line_id, title, description, rule_version_id, zone_ids_json, section_ids_json, status, version, created_at, updated_at)
		 VALUES(?,?,?,?,?,?,?,1,?,?)`,
		p.LineID, p.Title, p.Description, p.RuleVersionID, p.ZoneIDsJSON, p.SectionIDsJSON,
		domain.PlanStatusDraft, now, now)
	if err != nil {
		return nil, err
	}
	p.ID = id
	p.Status = domain.PlanStatusDraft
	p.Version = 1
	p.UpdatedAt = now
	return p, nil
}

// GetPlan 按 ID 查询计划。
func (r *Repos) GetPlan(ctx context.Context, id int64) (*domain.Plan, error) {
	p, err := scanPlan(r.q.QueryRowContext(ctx,
		`SELECT `+planCols+` FROM plans WHERE id = ?`, id))
	if err != nil {
		if err == sql.ErrNoRows {
			return nil, ErrNotFound
		}
		return nil, err
	}
	return p, nil
}

// ListPlans 稳定分页查询计划。
func (r *Repos) ListPlans(ctx context.Context, f PlanFilter, cursor int64, limit int) ([]domain.Plan, error) {
	where, args := []string{}, []any{}
	if f.LineID > 0 {
		where = append(where, "line_id = ?")
		args = append(args, f.LineID)
	}
	if status := f.Status; status != "" {
		where = append(where, "status = ?")
		args = append(args, status)
	}
	items := []domain.Plan{}
	err := listQuery(ctx, r.q, `SELECT `+planCols+` FROM plans`,
		where, args, cursor, limit, func(rows *sql.Rows) error {
			for rows.Next() {
				p, err := scanPlan(rows)
				if err != nil {
					return err
				}
				items = append(items, *p)
			}
			return nil
		})
	return items, err
}

// ApprovePlan 批准计划并写入冻结快照（乐观锁）。
func (r *Repos) ApprovePlan(ctx context.Context, id, version int64, snapshot, zoneIDs, sectionIDs, actor string, now int64) error {
	return execUpdate(ctx, r.q,
		`UPDATE plans SET status = ?, rule_snapshot_json = ?, zone_ids_json = ?, section_ids_json = ?,
		 approved_at = ?, approved_by = ?, version = version + 1, updated_at = ?
		 WHERE id = ? AND version = ? AND status = ?`,
		domain.PlanStatusApproved, snapshot, zoneIDs, sectionIDs, now, actor, now,
		id, version, domain.PlanStatusDraft)
}

// UpdatePlanStatus 通用计划状态推进（乐观锁）。
func (r *Repos) UpdatePlanStatus(ctx context.Context, id, version int64, from, to string, now int64) error {
	return execUpdate(ctx, r.q,
		`UPDATE plans SET status = ?, version = version + 1, updated_at = ?
		 WHERE id = ? AND version = ? AND status = ?`,
		to, now, id, version, from)
}
