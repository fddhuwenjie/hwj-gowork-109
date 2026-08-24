# 调用示例

以下示例假设服务运行于 `http://localhost:8080`，使用 `curl` 演示完整业务链。

## 1. 线路建档与拓扑

```bash
# 创建线路
curl -s -X POST localhost:8080/api/v1/lines \
  -H 'Content-Type: application/json' \
  -d '{"code":"L1","name":"一号线"}'

# 创建区间
curl -s -X POST localhost:8080/api/v1/sections \
  -d '{"line_id":1,"code":"S1","name":"火车站-人民广场","start_km":0.0,"end_km":2.4}'
curl -s -X POST localhost:8080/api/v1/sections \
  -d '{"line_id":1,"code":"S2","name":"人民广场-体育馆","start_km":2.4,"end_km":5.1}'

# 创建供电分区并绑定区段
curl -s -X POST localhost:8080/api/v1/power-zones \
  -d '{"line_id":1,"code":"Z1","name":"一区"}'
curl -s -X POST localhost:8080/api/v1/power-zones/1/sections -d '{"section_id":1}'
curl -s -X POST localhost:8080/api/v1/power-zones/1/sections -d '{"section_id":2}'

# 登记设备
curl -s -X POST localhost:8080/api/v1/devices \
  -d '{"zone_id":1,"section_id":1,"kind":"隔离开关","code":"QS-01","name":"火车站下行隔离开关"}'
```

## 2. 规则启用与计划冻结

```bash
curl -s -X POST localhost:8080/api/v1/rule-versions \
  -d '{"line_id":1,"version_no":"v2026.1","content":{"grounding_valid_minutes":240,"permit_valid_minutes":120,"defect_escalate_hours":24,"blockade_max_hours":8,"window_max_hours":12,"grounding_warn_minutes":30}}'
curl -s -X POST localhost:8080/api/v1/rule-versions/1/activate -d '{"actor":"调度员甲"}'

curl -s -X POST localhost:8080/api/v1/plans \
  -d '{"line_id":1,"title":"接触网年检","description":"一号线一区年检","zone_ids":[1],"section_ids":[1,2]}'
curl -s -X POST localhost:8080/api/v1/plans/1/approve -d '{"actor":"主任","version":1}'
```

## 3. 天窗申请与批准

```bash
NOW=$(date +%s%3N)
START=$((NOW + 3600000))
END=$((START + 7200000))

curl -s -X POST localhost:8080/api/v1/windows \
  -H 'Idempotency-Key: win-apply-001' \
  -d "{\"plan_id\":1,\"zone_id\":1,\"start_at\":$START,\"end_at\":$END}"

curl -s -X POST localhost:8080/api/v1/windows/1/grant \
  -d '{"actor":"调度员乙","impact_confirmed":true,"impact_note":"二号线邻线已确认","version":1}'
```

## 4. 封锁、接地与作业

```bash
curl -s -X POST localhost:8080/api/v1/blockades \
  -d '{"window_id":1,"command_no":"BLK-2026-0001","issued_by":"电调甲","section_ids":[1,2]}'

curl -s -X POST localhost:8080/api/v1/groundings \
  -d '{"blockade_id":1,"section_ids":[1,2],"points":["K0+100","K4+900"],"verifier":"验电人张三"}'

curl -s -X POST localhost:8080/api/v1/workgroups \
  -d '{"window_id":1,"name":"检修一组","leader":"组长李四","members":["李四","王五","赵六"]}'
curl -s -X POST localhost:8080/api/v1/workgroups/1/checkins -d '{"member":"李四"}'
curl -s -X POST localhost:8080/api/v1/workgroups/1/checkins -d '{"member":"王五"}'
curl -s -X POST localhost:8080/api/v1/workgroups/1/checkins -d '{"member":"赵六"}'
```

## 5. 缺陷与复测

```bash
curl -s -X POST localhost:8080/api/v1/defects \
  -d '{"window_id":1,"device_id":1,"section_id":1,"title":"定位器偏移","level":"medium","description":"偏移超限","found_by":"王五"}'
curl -s -X POST localhost:8080/api/v1/defects/1/start -d '{"actor":"王五","version":1}'
curl -s -X POST localhost:8080/api/v1/defects/1/close \
  -d '{"actor":"组长李四","version":2,"retest":{"result":"passed","conclusion":"复测合格","tested_by":"检测员钱七","tested_at":'$NOW'}}'
```

## 6. 送电复核与开通

```bash
curl -s -X POST localhost:8080/api/v1/workgroups/1/finish -d '{"actor":"组长李四","version":2}'
curl -s -X POST localhost:8080/api/v1/power-requests \
  -d '{"window_id":1,"applied_by":"组长李四"}'
curl -s -X POST localhost:8080/api/v1/power-requests/1/approve \
  -d '{"reviewer":"复核人周八","version":1}'
curl -s -X POST localhost:8080/api/v1/groundings/1/remove -d '{"actor":"验电人张三"}'
```

## 7. 风险查询

```bash
curl -s 'localhost:8080/api/v1/queries/unopened-sections?within_minutes=120'
curl -s 'localhost:8080/api/v1/queries/zone-conflicts'
curl -s 'localhost:8080/api/v1/queries/defect-trends?days=30'
curl -s 'localhost:8080/api/v1/queries/grounding-expiring?within_minutes=60'
curl -s 'localhost:8080/api/v1/queries/permit-gaps?window_id=1'
```

## 8. 分页与幂等

```bash
# 游标分页
curl -s 'localhost:8080/api/v1/defects?limit=10'
curl -s 'localhost:8080/api/v1/defects?limit=10&cursor=<next_cursor>'

# 幂等：重复提交返回首次结果
curl -s -X POST localhost:8080/api/v1/windows -H 'Idempotency-Key: win-apply-001' \
  -d "{\"plan_id\":1,\"zone_id\":1,\"start_at\":$START,\"end_at\":$END}"
```
