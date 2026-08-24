# 接口契约

统一约定：

- 基础路径 `/api/v1`，请求与响应均为 JSON。
- 写接口（POST）支持请求头 `Idempotency-Key`；携带相同键的重复请求返回首次响应。
- 可变实体响应含 `version` 字段；更新类动作需回传 `version` 做乐观锁，冲突返回 409。
- 列表接口使用游标分页：`?cursor=<上次返回的 next_cursor>&limit=<1..100>`，
  响应为 `{"items": [...], "next_cursor": "...", "has_more": true}`，按 `id` 升序稳定分页。
- 时间字段均为 Unix 毫秒。

## 统一错误

```json
{"error": {"code": "validation", "message": "中文错误说明", "details": {}}}
```

| HTTP | code | 场景 |
| --- | --- | --- |
| 400 | `validation` | 参数校验失败 |
| 401 | `unauthorized` | （预留） |
| 404 | `not_found` | 资源不存在 |
| 409 | `state_conflict` / `version_conflict` / `idempotency_conflict` / `rule_violation` | 状态机非法、乐观锁冲突、幂等键负载不一致、业务规则不满足 |
| 500 | `internal` | 内部错误 |

## 资源端点

### 线路与拓扑

| 方法 | 路径 | 说明 |
| --- | --- | --- |
| POST | `/lines` | 创建线路 `{code,name}` |
| GET | `/lines` | 分页查询（`status` 过滤） |
| GET | `/lines/{id}` | 详情 |
| POST | `/lines/{id}/adjacency` | 添加邻线 `{adjacent_line_id}`（双向写入） |
| POST | `/sections` | 创建区间 `{line_id,code,name,start_km,end_km}` |
| GET | `/sections` | 分页查询（`line_id` 过滤） |
| POST | `/power-zones` | 创建分区 `{line_id,code,name}` |
| GET | `/power-zones` | 分页查询（`line_id` 过滤） |
| POST | `/power-zones/{id}/sections` | 绑定区段 `{section_id}` |
| GET | `/power-zones/{id}/sections` | 分区覆盖的区段列表 |
| POST | `/devices` | 登记设备 `{zone_id,section_id,kind,code,name}` |
| GET | `/devices` | 分页查询（`zone_id`,`status` 过滤） |
| POST | `/devices/{id}/disable` | 停用 `{reason,actor}`（审计保留） |

### 规则与计划

| 方法 | 路径 | 说明 |
| --- | --- | --- |
| POST | `/rule-versions` | 新建规则版本 `{line_id,version_no,content}` |
| POST | `/rule-versions/{id}/activate` | 启用（旧版本自动退役） |
| GET | `/rule-versions` | 分页查询（`line_id`,`status` 过滤） |
| POST | `/plans` | 创建计划 `{line_id,title,description,zone_ids,section_ids}` |
| POST | `/plans/{id}/approve` | 批准并冻结快照 `{actor,version}` |
| POST | `/plans/{id}/cancel` | 取消 `{actor,version}` |
| GET | `/plans` / `/plans/{id}` | 查询 |

### 天窗与封锁

| 方法 | 路径 | 说明 |
| --- | --- | --- |
| POST | `/windows` | 申请窗口 `{plan_id,zone_id,start_at,end_at}`（重叠校验） |
| POST | `/windows/{id}/grant` | 批准 `{actor,impact_confirmed,impact_note,version}` |
| POST | `/windows/{id}/reject` | 驳回 `{actor,reason,version}` |
| POST | `/windows/{id}/cancel` | 取消 `{actor,version}` |
| GET | `/windows` / `/windows/{id}` | 查询（`zone_id`,`status` 过滤） |
| POST | `/blockades` | 下达封锁 `{window_id,command_no,issued_by,section_ids}`，同事务启用窗口与作业组 |
| POST | `/blockades/{id}/lift` | 解除（内部由许可签发联动，亦支持手工） |
| GET | `/blockades` / `/blockades/{id}` | 查询 |

### 接地、作业组、缺陷、复测

| 方法 | 路径 | 说明 |
| --- | --- | --- |
| POST | `/groundings` | 验电接地确认 `{blockade_id,section_ids,points,verifier}` |
| POST | `/groundings/{id}/extend` | 续期 `{actor,valid_until,version}` |
| POST | `/groundings/{id}/remove` | 撤除 `{actor}`，同事务签发许可、解除封锁、关闭窗口 |
| GET | `/groundings` | 查询（`status` 过滤） |
| POST | `/workgroups` | 组建 `{window_id,name,leader,members}` |
| POST | `/workgroups/{id}/checkins` | 签到 `{member}`（幂等） |
| POST | `/workgroups/{id}/finish` | 完工 `{actor,version}`（需全员签到） |
| GET | `/workgroups` / `/workgroups/{id}` | 查询（含签到明细） |
| POST | `/defects` | 登记 `{window_id,device_id?,section_id,title,level,description,found_by}` |
| POST | `/defects/{id}/start` | 开始处理 `{actor,version}` |
| POST | `/defects/{id}/close` | 关闭 `{actor,version,retest:{result,conclusion,tested_by,tested_at}}`，同事务验收复测 |
| GET | `/defects` / `/defects/{id}` | 查询（`window_id`,`status`,`level` 过滤） |
| POST | `/retests` | 独立提交复测 `{defect_id,result,conclusion,tested_by,tested_at}`；迟到自动标记 |
| POST | `/retests/{id}/accept` | 验收 `{actor}`；迟到结果不得验收 |
| GET | `/retests` | 查询（`defect_id` 过滤） |

### 送电与开通

| 方法 | 路径 | 说明 |
| --- | --- | --- |
| POST | `/power-requests` | 申请 `{window_id,applied_by}`（签到/缺陷/接地前置校验） |
| POST | `/power-requests/{id}/approve` | 复核通过 `{reviewer,version}`（≠ 验电人） |
| POST | `/power-requests/{id}/reject` | 复核驳回 `{reviewer,reason,version}` |
| GET | `/power-requests` | 查询 |
| GET | `/permits` / `/permits/{id}` | 查询 |
| POST | `/permits/{id}/revoke` | 撤销 `{actor,reason,version}` |

### 风险查询

| 方法 | 路径 | 说明 |
| --- | --- | --- |
| GET | `/queries/unopened-sections?within_minutes=120` | 临近发车仍未开通区间 |
| GET | `/queries/zone-conflicts` | 供电分区冲突检测 |
| GET | `/queries/defect-trends?days=30` | 重复缺陷趋势 |
| GET | `/queries/grounding-expiring?within_minutes=60` | 接地措施即将失效 |
| GET | `/queries/permit-gaps?window_id=N` | 开通前置条件缺口 |

### 其他

| 方法 | 路径 | 说明 |
| --- | --- | --- |
| GET | `/healthz` | 健康检查（含数据库探活） |
| GET | `/audits` | 审计查询（`entity`,`entity_id` 过滤） |
| GET | `/notifications` | 作业告警查询 |
| GET | `/jobs` | 后台作业查询（`status` 过滤） |
| GET | `/` | Web 页面（天窗编排、封锁状态、缺陷复测、送电风险） |
