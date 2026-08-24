# 状态转换表

所有状态转换由领域状态机校验，非法转换返回 `409 state_conflict`。
每次成功转换都会写入审计记录并使用乐观锁递增版本号。

## 1. 检修计划 Plan

| 当前状态 | 动作 | 目标状态 | 约束 |
| --- | --- | --- | --- |
| （无） | 创建 | `draft` | 线路存在；规则版本已启用 |
| `draft` | 批准 approve | `approved` | 冻结规则快照、分区集合、影响区段集合 |
| `draft` | 取消 cancel | `cancelled` | — |
| `approved` | 完成 complete | `completed` | 关联窗口均已关闭 |
| `approved` | 取消 cancel | `cancelled` | 无进行中窗口 |

## 2. 天窗窗口 Window

| 当前状态 | 动作 | 目标状态 | 约束 |
| --- | --- | --- | --- |
| （无） | 申请 | `applied` | 计划已批准；分区属于计划冻结集合；与同分区已批准/作业中窗口时间不重叠 |
| `applied` | 批准 grant | `granted` | 邻线影响校核已确认 |
| `applied` | 驳回 reject | `rejected` | — |
| `granted` | 启用 activate | `active` | 与封锁下达同事务（由封锁端点触发） |
| `active` | 关闭 close | `closed` | 许可已签发（由许可签发联动） |
| `granted` | 取消 cancel | `cancelled` | 尚未下达封锁 |

## 3. 封锁命令 Blockade

| 当前状态 | 动作 | 目标状态 | 约束 |
| --- | --- | --- | --- |
| （无） | 下达 issue | `effective` | 窗口 `granted`；区段覆盖计划影响区段；同事务将窗口置为 `active`、作业组置为 `working` |
| `effective` | 解除 lift | `lifted` | 接地已撤除且许可已签发（由许可签发联动） |
| `effective` | 超时标记 | `effective`（`timeout_flag=1`） | 后台作业在超过解除期限时置位并审计 |

## 4. 验电接地 Grounding

| 当前状态 | 动作 | 目标状态 | 约束 |
| --- | --- | --- | --- |
| （无） | 登记确认 confirm | `confirmed` | 封锁 `effective`；区段覆盖封锁区段；记录验电人与有效期 |
| `confirmed` | 续期 extend | `confirmed` | 延长有效期（乐观锁） |
| `confirmed` | 撤除 remove | `removed` | 送电申请已批准；与许可签发、封锁解除同事务 |

## 5. 作业组 WorkGroup / 签到 CheckIn

| 当前状态 | 动作 | 目标状态 | 约束 |
| --- | --- | --- | --- |
| （无） | 组建 | `formed` | 窗口已存在 |
| `formed` | 开工 | `working` | 由封锁下达联动 |
| `working` | 完工 finish | `finished` | 全员已签到 |
| 签到 | 成员签到 | （记录） | 同组成员幂等；窗口未关闭 |

## 6. 缺陷 Defect

| 当前状态 | 动作 | 目标状态 | 约束 |
| --- | --- | --- | --- |
| （无） | 登记 | `open` | 窗口存在；设备（如填）存在且未停用 |
| `open` | 开始处理 | `processing` | — |
| `processing` | 关闭 close | `closed` | 同事务验收一条 `passed` 复测；写入关闭人与关闭时间 |
| `open`/`processing` | 升级 | 同级（`level` 提升） | 后台作业超过升级时限自动升级并审计 |

## 7. 复测结果 Retest

| 属性 | 说明 |
| --- | --- |
| `result` | `passed` / `failed` |
| `accepted` | 验收后置 `true`；缺陷关闭事务内置 `true` |
| `late` | 缺陷已关闭或许可已签发后到达的复测置 `true`，且 `accepted=false`，不覆盖当前结论 |

## 8. 送电申请 PowerRequest

| 当前状态 | 动作 | 目标状态 | 约束 |
| --- | --- | --- | --- |
| （无） | 申请 apply | `applied` | 全员签到；无未关闭缺陷；接地处于 `confirmed` |
| `applied` | 复核通过 approve | `approved` | 复核人 ≠ 验电人 |
| `applied` | 复核驳回 reject | `rejected` | 填写驳回原因 |

## 9. 开通许可 Permit

| 当前状态 | 动作 | 目标状态 | 约束 |
| --- | --- | --- | --- |
| （无） | 签发 issue | `issued` | 送电申请 `approved`；与撤除接地、解除封锁、关闭窗口同事务 |
| `issued` | 到期 | `expired` | 后台作业在超过有效期时置位并审计 |
| `issued` | 撤销 revoke | `revoked` | 人工撤销并审计 |
