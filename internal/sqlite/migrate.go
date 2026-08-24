package sqlite

import (
	"context"
	"strings"
)

// Repos 仓储集合，绑定到 Querier（连接池或事务）。
// 每个实体的仓储方法分散在以实体命名的文件中。
type Repos struct {
	q Querier
}

// Q 返回底层 Querier（供内部组合查询使用）。
func (r *Repos) Q() Querier { return r.q }

// schema 数据库结构定义。
const schema = `
CREATE TABLE IF NOT EXISTS lines (
  id INTEGER PRIMARY KEY AUTOINCREMENT,
  code TEXT NOT NULL UNIQUE,
  name TEXT NOT NULL,
  status TEXT NOT NULL,
  created_at INTEGER NOT NULL,
  updated_at INTEGER NOT NULL
);

CREATE TABLE IF NOT EXISTS sections (
  id INTEGER PRIMARY KEY AUTOINCREMENT,
  line_id INTEGER NOT NULL REFERENCES lines(id),
  code TEXT NOT NULL,
  name TEXT NOT NULL,
  start_km REAL NOT NULL,
  end_km REAL NOT NULL,
  status TEXT NOT NULL,
  version INTEGER NOT NULL DEFAULT 1,
  created_at INTEGER NOT NULL,
  updated_at INTEGER NOT NULL,
  UNIQUE(line_id, code)
);

CREATE TABLE IF NOT EXISTS line_adjacency (
  id INTEGER PRIMARY KEY AUTOINCREMENT,
  line_id INTEGER NOT NULL REFERENCES lines(id),
  adjacent_line_id INTEGER NOT NULL REFERENCES lines(id),
  created_at INTEGER NOT NULL,
  UNIQUE(line_id, adjacent_line_id)
);

CREATE TABLE IF NOT EXISTS power_zones (
  id INTEGER PRIMARY KEY AUTOINCREMENT,
  line_id INTEGER NOT NULL REFERENCES lines(id),
  code TEXT NOT NULL,
  name TEXT NOT NULL,
  status TEXT NOT NULL,
  version INTEGER NOT NULL DEFAULT 1,
  created_at INTEGER NOT NULL,
  updated_at INTEGER NOT NULL,
  UNIQUE(line_id, code)
);

CREATE TABLE IF NOT EXISTS zone_sections (
  zone_id INTEGER NOT NULL REFERENCES power_zones(id),
  section_id INTEGER NOT NULL REFERENCES sections(id),
  created_at INTEGER NOT NULL,
  PRIMARY KEY(zone_id, section_id)
);

CREATE TABLE IF NOT EXISTS devices (
  id INTEGER PRIMARY KEY AUTOINCREMENT,
  zone_id INTEGER NOT NULL REFERENCES power_zones(id),
  section_id INTEGER NOT NULL REFERENCES sections(id),
  kind TEXT NOT NULL,
  code TEXT NOT NULL UNIQUE,
  name TEXT NOT NULL,
  status TEXT NOT NULL,
  disabled_reason TEXT NOT NULL DEFAULT '',
  disabled_at INTEGER NOT NULL DEFAULT 0,
  version INTEGER NOT NULL DEFAULT 1,
  created_at INTEGER NOT NULL,
  updated_at INTEGER NOT NULL
);

CREATE TABLE IF NOT EXISTS rule_versions (
  id INTEGER PRIMARY KEY AUTOINCREMENT,
  line_id INTEGER NOT NULL REFERENCES lines(id),
  version_no TEXT NOT NULL,
  content_json TEXT NOT NULL,
  status TEXT NOT NULL,
  activated_at INTEGER NOT NULL DEFAULT 0,
  created_at INTEGER NOT NULL,
  UNIQUE(line_id, version_no)
);

CREATE TABLE IF NOT EXISTS plans (
  id INTEGER PRIMARY KEY AUTOINCREMENT,
  line_id INTEGER NOT NULL REFERENCES lines(id),
  title TEXT NOT NULL,
  description TEXT NOT NULL DEFAULT '',
  rule_version_id INTEGER NOT NULL,
  rule_snapshot_json TEXT NOT NULL DEFAULT '',
  zone_ids_json TEXT NOT NULL DEFAULT '[]',
  section_ids_json TEXT NOT NULL DEFAULT '[]',
  status TEXT NOT NULL,
  approved_at INTEGER NOT NULL DEFAULT 0,
  approved_by TEXT NOT NULL DEFAULT '',
  version INTEGER NOT NULL DEFAULT 1,
  created_at INTEGER NOT NULL,
  updated_at INTEGER NOT NULL
);

CREATE TABLE IF NOT EXISTS windows (
  id INTEGER PRIMARY KEY AUTOINCREMENT,
  plan_id INTEGER NOT NULL REFERENCES plans(id),
  zone_id INTEGER NOT NULL REFERENCES power_zones(id),
  start_at INTEGER NOT NULL,
  end_at INTEGER NOT NULL,
  status TEXT NOT NULL,
  adjacent_lines_json TEXT NOT NULL DEFAULT '[]',
  impact_confirmed INTEGER NOT NULL DEFAULT 0,
  impact_note TEXT NOT NULL DEFAULT '',
  granted_by TEXT NOT NULL DEFAULT '',
  granted_at INTEGER NOT NULL DEFAULT 0,
  reject_reason TEXT NOT NULL DEFAULT '',
  version INTEGER NOT NULL DEFAULT 1,
  created_at INTEGER NOT NULL,
  updated_at INTEGER NOT NULL
);
CREATE INDEX IF NOT EXISTS idx_windows_zone ON windows(zone_id, status);

CREATE TABLE IF NOT EXISTS blockades (
  id INTEGER PRIMARY KEY AUTOINCREMENT,
  window_id INTEGER NOT NULL REFERENCES windows(id),
  zone_id INTEGER NOT NULL REFERENCES power_zones(id),
  section_ids_json TEXT NOT NULL DEFAULT '[]',
  command_no TEXT NOT NULL UNIQUE,
  issued_by TEXT NOT NULL,
  issued_at INTEGER NOT NULL,
  lift_deadline_at INTEGER NOT NULL,
  lifted_at INTEGER NOT NULL DEFAULT 0,
  timeout_flag INTEGER NOT NULL DEFAULT 0,
  status TEXT NOT NULL,
  version INTEGER NOT NULL DEFAULT 1,
  created_at INTEGER NOT NULL,
  updated_at INTEGER NOT NULL
);
CREATE INDEX IF NOT EXISTS idx_blockades_window ON blockades(window_id);

CREATE TABLE IF NOT EXISTS groundings (
  id INTEGER PRIMARY KEY AUTOINCREMENT,
  blockade_id INTEGER NOT NULL REFERENCES blockades(id),
  section_ids_json TEXT NOT NULL DEFAULT '[]',
  points_json TEXT NOT NULL DEFAULT '[]',
  verifier TEXT NOT NULL,
  verified_at INTEGER NOT NULL,
  valid_until INTEGER NOT NULL,
  removed_by TEXT NOT NULL DEFAULT '',
  removed_at INTEGER NOT NULL DEFAULT 0,
  status TEXT NOT NULL,
  version INTEGER NOT NULL DEFAULT 1,
  created_at INTEGER NOT NULL,
  updated_at INTEGER NOT NULL
);
CREATE INDEX IF NOT EXISTS idx_groundings_blockade ON groundings(blockade_id);

CREATE TABLE IF NOT EXISTS workgroups (
  id INTEGER PRIMARY KEY AUTOINCREMENT,
  window_id INTEGER NOT NULL REFERENCES windows(id),
  name TEXT NOT NULL,
  leader TEXT NOT NULL,
  members_json TEXT NOT NULL DEFAULT '[]',
  status TEXT NOT NULL,
  version INTEGER NOT NULL DEFAULT 1,
  created_at INTEGER NOT NULL,
  updated_at INTEGER NOT NULL
);
CREATE INDEX IF NOT EXISTS idx_workgroups_window ON workgroups(window_id);

CREATE TABLE IF NOT EXISTS checkins (
  id INTEGER PRIMARY KEY AUTOINCREMENT,
  workgroup_id INTEGER NOT NULL REFERENCES workgroups(id),
  member TEXT NOT NULL,
  signed_at INTEGER NOT NULL,
  UNIQUE(workgroup_id, member)
);

CREATE TABLE IF NOT EXISTS defects (
  id INTEGER PRIMARY KEY AUTOINCREMENT,
  window_id INTEGER NOT NULL REFERENCES windows(id),
  device_id INTEGER NOT NULL DEFAULT 0,
  section_id INTEGER NOT NULL,
  title TEXT NOT NULL,
  level TEXT NOT NULL,
  description TEXT NOT NULL DEFAULT '',
  status TEXT NOT NULL,
  found_by TEXT NOT NULL,
  found_at INTEGER NOT NULL,
  due_at INTEGER NOT NULL,
  escalations INTEGER NOT NULL DEFAULT 0,
  closed_by TEXT NOT NULL DEFAULT '',
  closed_at INTEGER NOT NULL DEFAULT 0,
  version INTEGER NOT NULL DEFAULT 1,
  created_at INTEGER NOT NULL,
  updated_at INTEGER NOT NULL
);
CREATE INDEX IF NOT EXISTS idx_defects_window ON defects(window_id, status);

CREATE TABLE IF NOT EXISTS retests (
  id INTEGER PRIMARY KEY AUTOINCREMENT,
  defect_id INTEGER NOT NULL REFERENCES defects(id),
  result TEXT NOT NULL,
  conclusion TEXT NOT NULL DEFAULT '',
  tested_by TEXT NOT NULL,
  tested_at INTEGER NOT NULL,
  accepted INTEGER NOT NULL DEFAULT 0,
  late INTEGER NOT NULL DEFAULT 0,
  created_at INTEGER NOT NULL
);
CREATE INDEX IF NOT EXISTS idx_retests_defect ON retests(defect_id);

CREATE TABLE IF NOT EXISTS power_requests (
  id INTEGER PRIMARY KEY AUTOINCREMENT,
  window_id INTEGER NOT NULL UNIQUE REFERENCES windows(id),
  applied_by TEXT NOT NULL,
  applied_at INTEGER NOT NULL,
  status TEXT NOT NULL,
  reviewer TEXT NOT NULL DEFAULT '',
  reviewed_at INTEGER NOT NULL DEFAULT 0,
  reject_reason TEXT NOT NULL DEFAULT '',
  version INTEGER NOT NULL DEFAULT 1,
  created_at INTEGER NOT NULL,
  updated_at INTEGER NOT NULL
);

CREATE TABLE IF NOT EXISTS permits (
  id INTEGER PRIMARY KEY AUTOINCREMENT,
  power_request_id INTEGER NOT NULL REFERENCES power_requests(id),
  window_id INTEGER NOT NULL REFERENCES windows(id),
  section_ids_json TEXT NOT NULL DEFAULT '[]',
  issued_by TEXT NOT NULL,
  issued_at INTEGER NOT NULL,
  expires_at INTEGER NOT NULL,
  revoke_reason TEXT NOT NULL DEFAULT '',
  status TEXT NOT NULL,
  version INTEGER NOT NULL DEFAULT 1,
  created_at INTEGER NOT NULL,
  updated_at INTEGER NOT NULL
);
CREATE INDEX IF NOT EXISTS idx_permits_window ON permits(window_id);

CREATE TABLE IF NOT EXISTS audits (
  id INTEGER PRIMARY KEY AUTOINCREMENT,
  entity TEXT NOT NULL,
  entity_id INTEGER NOT NULL,
  action TEXT NOT NULL,
  actor TEXT NOT NULL DEFAULT '',
  before_json TEXT NOT NULL DEFAULT '',
  after_json TEXT NOT NULL DEFAULT '',
  created_at INTEGER NOT NULL
);
CREATE INDEX IF NOT EXISTS idx_audits_entity ON audits(entity, entity_id);

CREATE TABLE IF NOT EXISTS idempotency_keys (
  key TEXT PRIMARY KEY,
  method TEXT NOT NULL,
  path TEXT NOT NULL,
  request_hash TEXT NOT NULL,
  status_code INTEGER NOT NULL,
  response_json TEXT NOT NULL,
  created_at INTEGER NOT NULL
);

CREATE TABLE IF NOT EXISTS jobs (
  id INTEGER PRIMARY KEY AUTOINCREMENT,
  type TEXT NOT NULL,
  payload_json TEXT NOT NULL DEFAULT '{}',
  run_at INTEGER NOT NULL,
  status TEXT NOT NULL,
  attempts INTEGER NOT NULL DEFAULT 0,
  max_attempts INTEGER NOT NULL DEFAULT 3,
  last_error TEXT NOT NULL DEFAULT '',
  created_at INTEGER NOT NULL,
  updated_at INTEGER NOT NULL
);
CREATE INDEX IF NOT EXISTS idx_jobs_due ON jobs(status, run_at);

CREATE TABLE IF NOT EXISTS notifications (
  id INTEGER PRIMARY KEY AUTOINCREMENT,
  job_type TEXT NOT NULL,
  ref_entity TEXT NOT NULL,
  ref_id INTEGER NOT NULL,
  message TEXT NOT NULL,
  created_at INTEGER NOT NULL
);
`

func (d *DB) migrate(ctx context.Context) error {
	tx, err := d.sqlDB.BeginTx(ctx, nil)
	if err != nil {
		return err
	}
	defer func() { _ = tx.Rollback() }()
	if _, err := tx.ExecContext(ctx, schema); err != nil {
		return err
	}
	return tx.Commit()
}

// isUniqueViolation 判断是否为唯一约束冲突。
func isUniqueViolation(err error) bool {
	if err == nil {
		return false
	}
	return strings.Contains(err.Error(), "UNIQUE constraint failed") ||
		strings.Contains(err.Error(), "constraint failed")
}
