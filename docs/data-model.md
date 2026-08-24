# 数据模型

所有表使用 SQLite，主键为自增整数，时间统一为 Unix 毫秒（`INTEGER`），
可变实体带 `version` 字段用于乐观锁。列表字段（区段集合等）以 JSON 数组文本存储。

## lines 线路

| 字段 | 类型 | 说明 |
| --- | --- | --- |
| id | INTEGER PK | — |
| code | TEXT UNIQUE | 线路编码 |
| name | TEXT | 名称 |
| status | TEXT | `enabled` / `disabled` |
| created_at / updated_at | INTEGER | 毫秒 |

## sections 线路区间

id, line_id(FK), code, name, start_km(REAL), end_km(REAL), status(`enabled`/`disabled`), version, created_at, updated_at。`UNIQUE(line_id, code)`。

## line_adjacency 邻线关系

id, line_id, adjacent_line_id，`UNIQUE(line_id, adjacent_line_id)`，双向各存一行。

## power_zones 供电分区

id, line_id(FK), code, name, status, version, created_at, updated_at。`UNIQUE(line_id, code)`。

## zone_sections 分区-区段映射

zone_id, section_id，`PRIMARY KEY(zone_id, section_id)`。

## devices 接触网设备

id, zone_id, section_id, kind, code UNIQUE, name, status(`in_service`/`disabled`),
disabled_reason, disabled_at, version, created_at, updated_at。停用为逻辑停用并审计。

## rule_versions 检修规则版本

id, line_id, version_no, content_json（见下）, status(`draft`/`active`/`retired`), activated_at, created_at。每线路至多一个 `active`。

content_json 字段：`grounding_valid_minutes`（接地有效时长）、`permit_valid_minutes`（许可有效时长）、
`defect_escalate_hours`（缺陷升级时限）、`blockade_max_hours`（封锁解除期限）、
`window_max_hours`（窗口最长时长）、`grounding_warn_minutes`（接地临期告警阈值）。

## plans 检修计划

id, line_id, title, description, rule_version_id, rule_snapshot_json（冻结的规则内容）,
zone_ids_json（冻结分区集合）, section_ids_json（冻结影响区段集合）,
status, approved_at, approved_by, version, created_at, updated_at。

## windows 天窗窗口

id, plan_id, zone_id, start_at, end_at, status, adjacent_lines_json（受影响邻线）,
impact_confirmed(0/1), impact_note, grant_by, granted_at, version, created_at, updated_at。

## blockades 封锁命令

id, window_id, zone_id, section_ids_json, command_no UNIQUE, issued_by, issued_at,
lift_deadline_at（解除期限）, lifted_at, timeout_flag(0/1), status, version, created_at, updated_at。

## groundings 验电接地

id, blockade_id, section_ids_json, points_json（接地点）, verifier（验电人）, verified_at,
valid_until, removed_by, removed_at, status, version, created_at, updated_at。

## workgroups 作业组

id, window_id, name, leader, members_json（计划成员名单）, status, version, created_at, updated_at。

## checkins 作业签到

id, workgroup_id, member, signed_at，`UNIQUE(workgroup_id, member)`（幂等）。

## defects 缺陷记录

id, window_id, device_id(可空), section_id, title, level(`low`/`medium`/`high`/`critical`),
description, status, found_by, found_at, due_at（升级时限）, escalations(已升级次数),
closed_by, closed_at, version, created_at, updated_at。

## retests 复测结果

id, defect_id, result(`passed`/`failed`), conclusion, tested_by, tested_at,
accepted(0/1), late(0/1), created_at。

## power_requests 送电申请

id, window_id, applied_by, applied_at, status, reviewer, reviewed_at, reject_reason,
version, created_at, updated_at。`UNIQUE(window_id)` 防止重复申请。

## permits 开通许可

id, power_request_id, window_id, section_ids_json, issued_by, issued_at, expires_at,
status, version, created_at, updated_at。

## audits 审计历史

id, entity, entity_id, action, actor, before_json, after_json, created_at。

## idempotency_keys 幂等键

key TEXT PK, method, path, status_code, response_json, created_at。

## jobs 后台作业

id, type, payload_json, run_at, status(`pending`/`running`/`done`/`failed`),
attempts, max_attempts, last_error, created_at, updated_at。

作业类型：`window_expiring`、`blockade_timeout`、`defect_escalation`、
`permit_expiry`、`retry_probe`（失败重试验证用）。

## notifications 作业告警

id, job_type, ref_entity, ref_id, message, created_at。由后台作业写入，供页面与查询使用。
