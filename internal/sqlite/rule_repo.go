package sqlite

import (
	"context"
	"database/sql"

	"hwj-gowork-109/internal/domain"
)

// RuleFilter 规则版本查询过滤。
type RuleFilter struct {
	LineID int64
	Status string
}

const ruleCols = `id, line_id, version_no, content_json, status, activated_at, created_at`

func scanRule(row interface{ Scan(...any) error }) (*domain.RuleVersion, error) {
	var rv domain.RuleVersion
	err := row.Scan(&rv.ID, &rv.LineID, &rv.VersionNo, &rv.ContentJSON, &rv.Status, &rv.ActivatedAt, &rv.CreatedAt)
	if err != nil {
		return nil, err
	}
	return &rv, nil
}

// CreateRuleVersion 新建规则版本（draft）。
func (r *Repos) CreateRuleVersion(ctx context.Context, lineID int64, versionNo, contentJSON string, now int64) (*domain.RuleVersion, error) {
	id, err := execInsert(ctx, r.q,
		`INSERT INTO rule_versions(line_id, version_no, content_json, status, created_at) VALUES(?,?,?,?,?)`,
		lineID, versionNo, contentJSON, domain.RuleStatusDraft, now)
	if err != nil {
		return nil, err
	}
	return &domain.RuleVersion{ID: id, LineID: lineID, VersionNo: versionNo, ContentJSON: contentJSON,
		Status: domain.RuleStatusDraft, CreatedAt: now}, nil
}

// GetRuleVersion 按 ID 查询规则版本。
func (r *Repos) GetRuleVersion(ctx context.Context, id int64) (*domain.RuleVersion, error) {
	rv, err := scanRule(r.q.QueryRowContext(ctx,
		`SELECT `+ruleCols+` FROM rule_versions WHERE id = ?`, id))
	if err != nil {
		if err == sql.ErrNoRows {
			return nil, ErrNotFound
		}
		return nil, err
	}
	return rv, nil
}

// ActiveRuleVersion 查询线路当前启用的规则版本。
func (r *Repos) ActiveRuleVersion(ctx context.Context, lineID int64) (*domain.RuleVersion, error) {
	rv, err := scanRule(r.q.QueryRowContext(ctx,
		`SELECT `+ruleCols+` FROM rule_versions WHERE line_id = ? AND status = ? ORDER BY id DESC LIMIT 1`,
		lineID, domain.RuleStatusActive))
	if err != nil {
		if err == sql.ErrNoRows {
			return nil, ErrNotFound
		}
		return nil, err
	}
	return rv, nil
}

// ActivateRuleVersion 启用规则版本；同线路旧版本同事务退役。
func (r *Repos) ActivateRuleVersion(ctx context.Context, id, lineID, now int64) error {
	if _, err := r.q.ExecContext(ctx,
		`UPDATE rule_versions SET status = ? WHERE line_id = ? AND status = ?`,
		domain.RuleStatusRetired, lineID, domain.RuleStatusActive); err != nil {
		return err
	}
	return execUpdate(ctx, r.q,
		`UPDATE rule_versions SET status = ?, activated_at = ? WHERE id = ? AND status = ?`,
		domain.RuleStatusActive, now, id, domain.RuleStatusDraft)
}

// ListRuleVersions 稳定分页查询规则版本。
func (r *Repos) ListRuleVersions(ctx context.Context, f RuleFilter, cursor int64, limit int) ([]domain.RuleVersion, error) {
	where, args := []string{}, []any{}
	if f.LineID > 0 {
		where = append(where, "line_id = ?")
		args = append(args, f.LineID)
	}
	if f.Status != "" {
		where = append(where, "status = ?")
		args = append(args, f.Status)
	}
	items := []domain.RuleVersion{}
	err := listQuery(ctx, r.q, `SELECT `+ruleCols+` FROM rule_versions`,
		where, args, cursor, limit, func(rows *sql.Rows) error {
			for rows.Next() {
				rv, err := scanRule(rows)
				if err != nil {
					return err
				}
				items = append(items, *rv)
			}
			return nil
		})
	return items, err
}
