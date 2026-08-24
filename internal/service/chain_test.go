package service_test

import (
	"testing"
	"time"

	"hwj-gowork-109/internal/domain"
	"hwj-gowork-109/internal/service"
	"hwj-gowork-109/internal/sqlite"
)

// TestFullChain 覆盖完整检修链：建档→拓扑→规则→计划→窗口→封锁→接地→签到→缺陷→复测→送电→撤除接地→开通。
func TestFullChain(t *testing.T) {
	e := newTestEnv(t)
	_, sectionID, zoneID, planID := e.scaffold(t)
	win, _, g := e.activeWindow(t, planID, zoneID, sectionID)

	// 缺陷登记→处理→关闭（复测验收同事务）。
	dev, err := e.svc.CreateDevice(e.ctx, zoneID, sectionID, "隔离开关", "QS-01", "隔离开关")
	if err != nil {
		t.Fatalf("登记设备失败: %v", err)
	}
	d, err := e.svc.CreateDefect(e.ctx, win.ID, dev.ID, sectionID, "定位器偏移", "medium", "", "王五")
	if err != nil {
		t.Fatalf("登记缺陷失败: %v", err)
	}
	if err := e.svc.StartDefect(e.ctx, d.ID, d.Version, "王五"); err != nil {
		t.Fatalf("缺陷开始处理失败: %v", err)
	}
	// 存在未关闭缺陷时不得申请送电。
	if _, err := e.svc.ApplyPowerRequest(e.ctx, win.ID, "李四"); err == nil {
		t.Fatal("存在未关闭缺陷时申请送电应失败")
	}
	d, _ = e.svc.GetDefect(e.ctx, d.ID)
	retest, err := e.svc.CloseDefect(e.ctx, d.ID, d.Version, "组长李四", service.RetestInput{
		Result: domain.RetestResultPassed, Conclusion: "复测合格", TestedBy: "钱七",
		TestedAt: e.clk.Now().UnixMilli(),
	})
	if err != nil {
		t.Fatalf("缺陷关闭失败: %v", err)
	}
	if !retest.Accepted || retest.Late {
		t.Fatal("关闭缺陷随附的复测应为已验收且非迟到")
	}

	// 送电申请→复核（复核人≠验电人）。
	pr, err := e.svc.ApplyPowerRequest(e.ctx, win.ID, "李四")
	if err != nil {
		t.Fatalf("送电申请失败: %v", err)
	}
	if err := e.svc.ApprovePowerRequest(e.ctx, pr.ID, pr.Version, "验电人张三"); err == nil {
		t.Fatal("复核人与验电人相同时应被拒绝")
	}
	if err := e.svc.ApprovePowerRequest(e.ctx, pr.ID, pr.Version, "周八"); err != nil {
		t.Fatalf("送电复核失败: %v", err)
	}

	// 撤除接地并签发许可（同事务）。
	g, _ = e.svc.GetGrounding(e.ctx, g.ID)
	permit, err := e.svc.RemoveGrounding(e.ctx, g.ID, g.Version, "张三")
	if err != nil {
		t.Fatalf("撤除接地失败: %v", err)
	}
	if permit.Status != domain.PermitStatusIssued {
		t.Fatalf("许可状态应为 issued，实际 %s", permit.Status)
	}
	win, _ = e.svc.GetWindow(e.ctx, win.ID)
	if win.Status != domain.WindowStatusClosed {
		t.Fatalf("窗口应为 closed，实际 %s", win.Status)
	}
	b2, _ := e.svc.GetBlockadeByWindow(e.ctx, win.ID)
	if b2.Status != domain.BlockadeStatusLifted {
		t.Fatalf("封锁应为 lifted，实际 %s", b2.Status)
	}

	// 迟到的复测不得覆盖当前开通结论。
	late, err := e.svc.SubmitRetest(e.ctx, d.ID, domain.RetestResultFailed, "补测", "钱七", e.clk.Now().UnixMilli())
	if err != nil {
		t.Fatalf("提交迟到复测失败: %v", err)
	}
	if !late.Late || late.Accepted {
		t.Fatal("许可签发后的复测应标记迟到且不得验收")
	}
	if err := e.svc.AcceptRetest(e.ctx, late.ID, "主任"); err == nil {
		t.Fatal("迟到复测不得验收")
	}

	// 开通前置条件缺口应为空。
	gaps, err := e.svc.QueryPermitGaps(e.ctx, win.ID)
	if err != nil {
		t.Fatalf("查询缺口失败: %v", err)
	}
	if !gaps.Ready || len(gaps.Gaps) != 0 {
		t.Fatalf("开通后不应存在缺口: %+v", gaps.Gaps)
	}
}

// TestWindowOverlap 同一供电分区窗口不得重叠。
func TestWindowOverlap(t *testing.T) {
	e := newTestEnv(t)
	_, _, zoneID, planID := e.scaffold(t)
	base := e.clk.Now().UnixMilli() + 3600_000
	if _, err := e.svc.ApplyWindow(e.ctx, planID, zoneID, base, base+7200_000); err != nil {
		t.Fatalf("首个窗口申请失败: %v", err)
	}
	// 重叠区间：起点落在已有窗口内。
	if _, err := e.svc.ApplyWindow(e.ctx, planID, zoneID, base+3600_000, base+10_800_000); err == nil {
		t.Fatal("重叠窗口应被拒绝")
	}
	// 相邻但不重叠（端点相接）应允许。
	if _, err := e.svc.ApplyWindow(e.ctx, planID, zoneID, base+7200_000, base+10_800_000); err != nil {
		t.Fatalf("端点相接的窗口不应视为重叠: %v", err)
	}
}

// TestWindowDurationRule 窗口时长受规则快照约束。
func TestWindowDurationRule(t *testing.T) {
	e := newTestEnv(t)
	_, _, zoneID, planID := e.scaffold(t)
	base := e.clk.Now().UnixMilli() + 3600_000
	over := base + int64(13)*3600_000 // 超过 window_max_hours=12
	if _, err := e.svc.ApplyWindow(e.ctx, planID, zoneID, base, over); err == nil {
		t.Fatal("超过规则上限的窗口应被拒绝")
	}
}

// TestBlockadeCoverage 封锁必须覆盖计划影响区段。
func TestBlockadeCoverage(t *testing.T) {
	e := newTestEnv(t)
	lineID, sectionID, zoneID, _ := e.scaffold(t)
	sec2, err := e.svc.CreateSection(e.ctx, lineID, "S2", "乙站-丙站", 2.4, 5.0)
	if err != nil {
		t.Fatalf("创建区间失败: %v", err)
	}
	if err := e.svc.BindZoneSection(e.ctx, zoneID, sec2.ID, "tester"); err != nil {
		t.Fatalf("绑定失败: %v", err)
	}
	plan, err := e.svc.CreatePlan(e.ctx, lineID, "年检2", "", []int64{zoneID}, []int64{sectionID, sec2.ID})
	if err != nil {
		t.Fatalf("创建计划失败: %v", err)
	}
	if _, err := e.svc.ApprovePlan(e.ctx, plan.ID, plan.Version, "主任"); err != nil {
		t.Fatalf("批准计划失败: %v", err)
	}
	win := e.grantedWindow(t, plan.ID, zoneID)
	// 只封锁一个区段，未覆盖全部影响区段，应被拒绝。
	if _, err := e.svc.IssueBlockade(e.ctx, win.ID, "BLK-C-1", "电调", []int64{sectionID}); err == nil {
		t.Fatal("封锁未覆盖计划影响区段应被拒绝")
	}
	if _, err := e.svc.IssueBlockade(e.ctx, win.ID, "BLK-C-1", "电调", []int64{sectionID, sec2.ID}); err != nil {
		t.Fatalf("覆盖完整后封锁应成功: %v", err)
	}
}

// TestGroundingCoverage 接地必须覆盖整个封锁区段。
func TestGroundingCoverage(t *testing.T) {
	e := newTestEnv(t)
	lineID, sectionID, zoneID, _ := e.scaffold(t)
	sec2, _ := e.svc.CreateSection(e.ctx, lineID, "S2", "乙站-丙站", 2.4, 5.0)
	_ = e.svc.BindZoneSection(e.ctx, zoneID, sec2.ID, "tester")
	plan, _ := e.svc.CreatePlan(e.ctx, lineID, "年检2", "", []int64{zoneID}, []int64{sectionID, sec2.ID})
	_, _ = e.svc.ApprovePlan(e.ctx, plan.ID, plan.Version, "主任")
	win := e.grantedWindow(t, plan.ID, zoneID)
	b, err := e.svc.IssueBlockade(e.ctx, win.ID, "BLK-G-1", "电调", []int64{sectionID, sec2.ID})
	if err != nil {
		t.Fatalf("封锁失败: %v", err)
	}
	if _, err := e.svc.ConfirmGrounding(e.ctx, b.ID, []int64{sectionID}, []string{"K0+100"}, "张三"); err == nil {
		t.Fatal("接地未覆盖整个封锁区段应被拒绝")
	}
	if _, err := e.svc.ConfirmGrounding(e.ctx, b.ID, []int64{sectionID, sec2.ID}, []string{"K0+100", "K4+900"}, "张三"); err != nil {
		t.Fatalf("覆盖完整后接地应成功: %v", err)
	}
}

// TestRuleSnapshotFrozen 计划批准后规则快照冻结，后续规则变更不影响该计划。
func TestRuleSnapshotFrozen(t *testing.T) {
	e := newTestEnv(t)
	lineID, _, zoneID, planID := e.scaffold(t)

	// 新版本规则：窗口最长 1 小时。
	rc := ruleContent()
	rc.WindowMaxHours = 1
	rv2, err := e.svc.CreateRuleVersion(e.ctx, lineID, "v2", rc)
	if err != nil {
		t.Fatalf("创建规则失败: %v", err)
	}
	if err := e.svc.ActivateRuleVersion(e.ctx, rv2.ID, "tester"); err != nil {
		t.Fatalf("启用规则失败: %v", err)
	}
	// 旧版本应已退役。
	old, _ := e.svc.ListRuleVersions(e.ctx, sqlite.RuleFilter{LineID: lineID, Status: domain.RuleStatusRetired}, 0, 10)
	if len(old) != 1 {
		t.Fatalf("应有 1 个退役规则版本，实际 %d", len(old))
	}
	// 已批准计划仍按冻结快照（12 小时）校验窗口时长。
	base := e.clk.Now().UnixMilli() + 3600_000
	if _, err := e.svc.ApplyWindow(e.ctx, planID, zoneID, base, base+3*3600_000); err != nil {
		t.Fatalf("冻结快照为 12 小时，3 小时窗口应允许: %v", err)
	}
}

// TestBlockadeRollback 封锁命令号重复时，窗口与作业组状态必须回滚。
func TestBlockadeRollback(t *testing.T) {
	e := newTestEnv(t)
	_, sectionID, zoneID, planID := e.scaffold(t)
	win1 := e.grantedWindow(t, planID, zoneID)
	b, err := e.svc.IssueBlockade(e.ctx, win1.ID, "BLK-DUP", "电调", []int64{sectionID})
	if err != nil {
		t.Fatalf("首次封锁失败: %v", err)
	}
	_ = b
	// 第二个窗口使用相同命令号，封锁插入失败，窗口状态必须回滚为 granted。
	e.clk.Advance(3 * time.Hour)
	win2 := e.grantedWindow(t, planID, zoneID)
	if _, err := e.svc.IssueBlockade(e.ctx, win2.ID, "BLK-DUP", "电调", []int64{sectionID}); err == nil {
		t.Fatal("重复命令号应失败")
	}
	win2After, _ := e.svc.GetWindow(e.ctx, win2.ID)
	if win2After.Status != domain.WindowStatusGranted {
		t.Fatalf("事务回滚后窗口应保持 granted，实际 %s", win2After.Status)
	}
}

// TestCheckinGating 未完成签到不得申请送电。
func TestCheckinGating(t *testing.T) {
	e := newTestEnv(t)
	_, sectionID, zoneID, planID := e.scaffold(t)
	win := e.grantedWindow(t, planID, zoneID)
	if _, err := e.svc.IssueBlockade(e.ctx, win.ID, "BLK-S-1", "电调", []int64{sectionID}); err != nil {
		t.Fatalf("封锁失败: %v", err)
	}
	b, _ := e.svc.GetBlockadeByWindow(e.ctx, win.ID)
	if _, err := e.svc.ConfirmGrounding(e.ctx, b.ID, []int64{sectionID}, []string{"K0+100"}, "张三"); err != nil {
		t.Fatalf("接地失败: %v", err)
	}
	grp, _ := e.svc.CreateWorkGroup(e.ctx, win.ID, "组1", "李四", []string{"李四", "王五"})
	if _, _, err := e.svc.CheckIn(e.ctx, grp.ID, "李四"); err != nil {
		t.Fatalf("签到失败: %v", err)
	}
	if _, err := e.svc.ApplyPowerRequest(e.ctx, win.ID, "李四"); err == nil {
		t.Fatal("未完成签到时申请送电应失败")
	}
	// 重复签到幂等。
	_, created, err := e.svc.CheckIn(e.ctx, grp.ID, "李四")
	if err != nil || created {
		t.Fatal("重复签到应幂等返回已有记录")
	}
	// 名单外成员不得签到。
	if _, _, err := e.svc.CheckIn(e.ctx, grp.ID, "陌生人"); err == nil {
		t.Fatal("名单外成员签到应被拒绝")
	}
}

// TestOptimisticLock 乐观锁冲突。
func TestOptimisticLock(t *testing.T) {
	e := newTestEnv(t)
	_, _, _, planID := e.scaffold(t)
	// 已批准计划 version=2，用过期的 version=1 取消应触发版本冲突。
	if err := e.svc.CancelPlan(e.ctx, planID, 1, "x"); err == nil {
		t.Fatal("过期版本应触发乐观锁冲突")
	}
	// 使用当前版本取消成功。
	plan, _ := e.svc.GetPlan(e.ctx, planID)
	if err := e.svc.CancelPlan(e.ctx, planID, plan.Version, "x"); err != nil {
		t.Fatalf("使用当前版本取消应成功: %v", err)
	}
	plan, _ = e.svc.GetPlan(e.ctx, planID)
	if plan.Status != domain.PlanStatusCancelled {
		t.Fatalf("计划应为 cancelled，实际 %s", plan.Status)
	}
}

// TestDeviceDisableAudit 设备停用保留审计。
func TestDeviceDisableAudit(t *testing.T) {
	e := newTestEnv(t)
	_, sectionID, zoneID, _ := e.scaffold(t)
	dev, err := e.svc.CreateDevice(e.ctx, zoneID, sectionID, "分段绝缘器", "FD-01", "分段绝缘器")
	if err != nil {
		t.Fatalf("登记设备失败: %v", err)
	}
	if err := e.svc.DisableDevice(e.ctx, dev.ID, dev.Version, "绝缘老化", "检修员"); err != nil {
		t.Fatalf("停用设备失败: %v", err)
	}
	dev, _ = e.svc.GetDevice(e.ctx, dev.ID)
	if dev.Status != domain.DeviceStatusDisabled || dev.DisabledReason != "绝缘老化" {
		t.Fatal("设备应为停用状态并记录原因")
	}
	audits, err := e.db.Repos().ListAudits(e.ctx, sqlite.AuditFilter{Entity: "device", EntityID: dev.ID}, 0, 10)
	if err != nil || len(audits) != 1 {
		t.Fatalf("应存在一条设备停用审计，实际 %d 条", len(audits))
	}
	if audits[0].Action != "disable" || audits[0].Actor != "检修员" {
		t.Fatalf("审计内容不正确: %+v", audits[0])
	}
	// 停用设备不得登记新缺陷。
	_, _, _, planID := e.scaffoldIDs(t)
	win := e.grantedWindow(t, planID, zoneID)
	if _, err := e.svc.CreateDefect(e.ctx, win.ID, dev.ID, sectionID, "新缺陷", "low", "", "王五"); err == nil {
		t.Fatal("停用设备登记缺陷应被拒绝")
	}
}

// scaffoldIDs 返回当前环境中的计划 id（同一环境仅一个已批准计划时使用）。
func (e *testEnv) scaffoldIDs(t *testing.T) (lineID, sectionID, zoneID, planID int64) {
	t.Helper()
	plans, err := e.svc.ListPlans(e.ctx, sqlite.PlanFilter{Status: domain.PlanStatusApproved}, 0, 10)
	if err != nil || len(plans) == 0 {
		t.Fatal("应存在已批准计划")
	}
	return 0, 0, 0, plans[0].ID
}

// TestDeviceListFilterByDisabled 验证按 disabled 状态筛选设备时只返回停用设备，
// 不混入在用设备——停用审计台账必须能准确列出待处理对象。
func TestDeviceListFilterByDisabled(t *testing.T) {
	e := newTestEnv(t)
	_, sectionID, zoneID, _ := e.scaffold(t)

	// 登记 3 台设备：dev1/dev2 将被停用，dev3 保持 in_service。
	dev1, err := e.svc.CreateDevice(e.ctx, zoneID, sectionID, "分段绝缘器", "FD-01", "分段绝缘器-1")
	if err != nil {
		t.Fatalf("登记设备1失败: %v", err)
	}
	dev2, err := e.svc.CreateDevice(e.ctx, zoneID, sectionID, "分段绝缘器", "FD-02", "分段绝缘器-2")
	if err != nil {
		t.Fatalf("登记设备2失败: %v", err)
	}
	if _, err := e.svc.CreateDevice(e.ctx, zoneID, sectionID, "隔离开关", "QS-01", "隔离开关-1"); err != nil {
		t.Fatalf("登记设备3失败: %v", err)
	}

	// 停用 dev1、dev2。
	if err := e.svc.DisableDevice(e.ctx, dev1.ID, dev1.Version, "绝缘老化", "检修员"); err != nil {
		t.Fatalf("停用设备1失败: %v", err)
	}
	if err := e.svc.DisableDevice(e.ctx, dev2.ID, dev2.Version, "机械损伤", "检修员"); err != nil {
		t.Fatalf("停用设备2失败: %v", err)
	}

	// 按 disabled 筛选：必须只返回停用设备，不得包含在用设备。
	items, err := e.svc.ListDevices(e.ctx, sqlite.DeviceFilter{Status: domain.DeviceStatusDisabled}, 0, 50)
	if err != nil {
		t.Fatalf("按 disabled 查询设备失败: %v", err)
	}
	if len(items) != 2 {
		t.Fatalf("停用审计台账应列出 2 台待处理停用设备，实际 %d 台", len(items))
	}
	for _, d := range items {
		if d.Status != domain.DeviceStatusDisabled {
			t.Fatalf("按 disabled 筛选返回了非停用设备: id=%d status=%s", d.ID, d.Status)
		}
	}

	// 反向校验：按 in_service 筛选应只返回 1 台在用设备。
	inSvc, err := e.svc.ListDevices(e.ctx, sqlite.DeviceFilter{Status: domain.DeviceStatusInService}, 0, 50)
	if err != nil {
		t.Fatalf("按 in_service 查询设备失败: %v", err)
	}
	if len(inSvc) != 1 || inSvc[0].Status != domain.DeviceStatusInService {
		t.Fatalf("按 in_service 筛选应仅返回 1 台在用设备，实际 %+v", inSvc)
	}

	// 不带状态条件时应返回全部 3 台。
	all, err := e.svc.ListDevices(e.ctx, sqlite.DeviceFilter{}, 0, 50)
	if err != nil {
		t.Fatalf("查询全部设备失败: %v", err)
	}
	if len(all) != 3 {
		t.Fatalf("不带状态筛选应返回全部 3 台设备，实际 %d 台", len(all))
	}
}
