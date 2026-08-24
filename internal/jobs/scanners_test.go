package jobs_test

import (
	"context"
	"errors"
	"testing"
	"time"

	"hwj-gowork-109/internal/domain"
	"hwj-gowork-109/internal/jobs"
	"hwj-gowork-109/internal/service"
	"hwj-gowork-109/internal/sqlite"
)

// chainEnv 扫描器测试环境：直接复用 service 构建业务链。
type chainEnv struct {
	ctx context.Context
	svc *service.Service
	db  *sqlite.DB
}

func ruleContent() domain.RuleContent {
	return domain.RuleContent{
		GroundingValidMinutes: 60,
		PermitValidMinutes:    30,
		DefectEscalateHours:   1,
		BlockadeMaxHours:      2,
		WindowMaxHours:        12,
		GroundingWarnMinutes:  30,
	}
}

// buildActiveChain 构建到封锁+接地+全员签到完成的环境。
func buildActiveChain(t *testing.T, db *sqlite.DB, clk interface{ Now() time.Time }, svc *service.Service) (*domain.Window, *domain.Blockade, *domain.Grounding) {
	t.Helper()
	ctx := context.Background()
	line, err := svc.CreateLine(ctx, "L1", "一号线")
	if err != nil {
		t.Fatalf("建线失败: %v", err)
	}
	sec, err := svc.CreateSection(ctx, line.ID, "S1", "A-B", 0, 2.4)
	if err != nil {
		t.Fatalf("建区间失败: %v", err)
	}
	zone, err := svc.CreateZone(ctx, line.ID, "Z1", "一区")
	if err != nil {
		t.Fatalf("建分区失败: %v", err)
	}
	if err := svc.BindZoneSection(ctx, zone.ID, sec.ID, "t"); err != nil {
		t.Fatalf("绑定失败: %v", err)
	}
	rv, err := svc.CreateRuleVersion(ctx, line.ID, "v1", ruleContent())
	if err != nil {
		t.Fatalf("建规则失败: %v", err)
	}
	if err := svc.ActivateRuleVersion(ctx, rv.ID, "t"); err != nil {
		t.Fatalf("启用规则失败: %v", err)
	}
	plan, err := svc.CreatePlan(ctx, line.ID, "年检", "", []int64{zone.ID}, []int64{sec.ID})
	if err != nil {
		t.Fatalf("建计划失败: %v", err)
	}
	if _, err := svc.ApprovePlan(ctx, plan.ID, plan.Version, "主任"); err != nil {
		t.Fatalf("批准计划失败: %v", err)
	}
	start := clk.Now().UnixMilli() + 3600_000
	win, err := svc.ApplyWindow(ctx, plan.ID, zone.ID, start, start+3600_000)
	if err != nil {
		t.Fatalf("申请窗口失败: %v", err)
	}
	if _, err := svc.GrantWindow(ctx, win.ID, win.Version, "调度", true, ""); err != nil {
		t.Fatalf("批准窗口失败: %v", err)
	}
	b, err := svc.IssueBlockade(ctx, win.ID, "BLK-J-1", "电调", []int64{sec.ID})
	if err != nil {
		t.Fatalf("封锁失败: %v", err)
	}
	g, err := svc.ConfirmGrounding(ctx, b.ID, []int64{sec.ID}, []string{"K0"}, "张三")
	if err != nil {
		t.Fatalf("接地失败: %v", err)
	}
	return win, b, g
}

// TestScanBlockadeTimeout 封锁超时扫描：超过解除期限置超时标记并告警。
func TestScanBlockadeTimeout(t *testing.T) {
	db, clk, _, svc := newDeps(t)
	ctx := context.Background()
	_, b, _ := buildActiveChain(t, db, clk, svc)

	// 未到期限前扫描：无变化。
	if err := jobs.ScanBlockadeTimeout(ctx, &jobs.Deps{DB: db, Clock: clk}); err != nil {
		t.Fatalf("扫描失败: %v", err)
	}
	b2, _ := db.Repos().GetBlockade(ctx, b.ID)
	if b2.TimeoutFlag {
		t.Fatal("未到解除期限不应置超时标记")
	}
	// 超过 blockade_max_hours=2 小时后扫描。
	clk.Advance(3 * time.Hour)
	if err := jobs.ScanBlockadeTimeout(ctx, &jobs.Deps{DB: db, Clock: clk}); err != nil {
		t.Fatalf("扫描失败: %v", err)
	}
	b2, _ = db.Repos().GetBlockade(ctx, b.ID)
	if !b2.TimeoutFlag {
		t.Fatal("超过解除期限应置超时标记")
	}
	exists, _ := db.Repos().NotificationExists(ctx, domain.JobTypeBlockadeTimeout, domain.EntityBlockade, b.ID)
	if !exists {
		t.Fatal("应产生封锁超时告警")
	}
}

// countTimeoutAudits 统计某封锁的 timeout 审计条数。
func countTimeoutAudits(t *testing.T, db *sqlite.DB, blockadeID int64) int {
	t.Helper()
	audits, err := db.Repos().ListAudits(context.Background(), sqlite.AuditFilter{
		Entity: domain.EntityBlockade, EntityID: blockadeID,
	}, 0, 100)
	if err != nil {
		t.Fatalf("查询审计失败: %v", err)
	}
	n := 0
	for _, a := range audits {
		if a.Action == "timeout" {
			n++
		}
	}
	return n
}

// countTimeoutNotifications 统计某封锁的封锁超时告警条数。
func countTimeoutNotifications(t *testing.T, db *sqlite.DB, blockadeID int64) int {
	t.Helper()
	notes, err := db.Repos().ListNotifications(context.Background(), domain.JobTypeBlockadeTimeout, 0, 100)
	if err != nil {
		t.Fatalf("查询告警失败: %v", err)
	}
	n := 0
	for _, nt := range notes {
		if nt.RefEntity == domain.EntityBlockade && nt.RefID == blockadeID {
			n++
		}
	}
	return n
}

// TestScanBlockadeTimeoutIdempotent 重复扫描同一已置超时的封锁必须保持幂等：
// 不再递增版本、不再写审计、不再重复告警。底层 MarkBlockadeTimeout 对已标记记录应返回版本冲突。
func TestScanBlockadeTimeoutIdempotent(t *testing.T) {
	db, clk, _, svc := newDeps(t)
	ctx := context.Background()
	_, b, _ := buildActiveChain(t, db, clk, svc)

	// 推进到超过解除期限后首次扫描：置超时标记、写一条审计、写一条告警。
	clk.Advance(3 * time.Hour)
	deps := &jobs.Deps{DB: db, Clock: clk}
	if err := jobs.ScanBlockadeTimeout(ctx, deps); err != nil {
		t.Fatalf("首次扫描失败: %v", err)
	}
	b1, _ := db.Repos().GetBlockade(ctx, b.ID)
	if !b1.TimeoutFlag {
		t.Fatal("首次扫描后应置超时标记")
	}
	if audits := countTimeoutAudits(t, db, b.ID); audits != 1 {
		t.Fatalf("首次扫描应写 1 条 timeout 审计，实际 %d 条", audits)
	}
	if notes := countTimeoutNotifications(t, db, b.ID); notes != 1 {
		t.Fatalf("首次扫描应写 1 条超时告警，实际 %d 条", notes)
	}

	// 第二次重复扫描同一已标记封锁：必须幂等，不产生任何副作用。
	if err := jobs.ScanBlockadeTimeout(ctx, deps); err != nil {
		t.Fatalf("重复扫描不应返回错误，实际 %v", err)
	}
	b2, _ := db.Repos().GetBlockade(ctx, b.ID)
	if b2.Version != b1.Version {
		t.Fatalf("重复扫描不应递增版本，期望 %d 实际 %d", b1.Version, b2.Version)
	}
	if b2.UpdatedAt != b1.UpdatedAt {
		t.Fatalf("重复扫描不应更新 updated_at，期望 %d 实际 %d", b1.UpdatedAt, b2.UpdatedAt)
	}
	if audits := countTimeoutAudits(t, db, b.ID); audits != 1 {
		t.Fatalf("重复扫描不应新增 timeout 审计，期望 1 实际 %d 条", audits)
	}
	if notes := countTimeoutNotifications(t, db, b.ID); notes != 1 {
		t.Fatalf("重复扫描不应新增告警，期望 1 实际 %d 条", notes)
	}

	// 底层仓储：对已置超时标记的封锁再次置超时应返回版本冲突。
	err := db.Repos().MarkBlockadeTimeout(ctx, b.ID, clk.Now().UnixMilli())
	if !errors.Is(err, sqlite.ErrVersionConflict) {
		t.Fatalf("已标记封锁再次置超时应返回 ErrVersionConflict，实际 %v", err)
	}
}

// TestScanDefectEscalation 缺陷升级扫描。
func TestScanDefectEscalation(t *testing.T) {
	db, clk, _, svc := newDeps(t)
	ctx := context.Background()
	win, _, _ := buildActiveChain(t, db, clk, svc)
	secID := int64(1)
	d, err := svc.CreateDefect(ctx, win.ID, 0, secID, "螺栓松动", "low", "", "王五")
	if err != nil {
		t.Fatalf("登记缺陷失败: %v", err)
	}
	// 超过升级时限（1 小时）。
	clk.Advance(2 * time.Hour)
	if err := jobs.ScanDefectEscalation(1)(ctx, &jobs.Deps{DB: db, Clock: clk}); err != nil {
		t.Fatalf("扫描失败: %v", err)
	}
	d2, _ := db.Repos().GetDefect(ctx, d.ID)
	if d2.Level != domain.DefectLevelMedium || d2.Escalations != 1 {
		t.Fatalf("缺陷应升级为 medium 且次数为 1，实际 %s/%d", d2.Level, d2.Escalations)
	}
}

// TestScanPermitExpiry 许可到期扫描。
func TestScanPermitExpiry(t *testing.T) {
	db, clk, _, svc := newDeps(t)
	ctx := context.Background()
	win, b, g := buildActiveChain(t, db, clk, svc)
	grp, err := svc.CreateWorkGroup(ctx, win.ID, "组1", "李四", []string{"李四"})
	if err != nil {
		t.Fatalf("建组失败: %v", err)
	}
	if _, _, err := svc.CheckIn(ctx, grp.ID, "李四"); err != nil {
		t.Fatalf("签到失败: %v", err)
	}
	if err := svc.FinishWorkGroup(ctx, grp.ID, grp.Version, "李四"); err != nil {
		t.Fatalf("完工失败: %v", err)
	}
	pr, err := svc.ApplyPowerRequest(ctx, win.ID, "李四")
	if err != nil {
		t.Fatalf("送电申请失败: %v", err)
	}
	if err := svc.ApprovePowerRequest(ctx, pr.ID, pr.Version, "周八"); err != nil {
		t.Fatalf("复核失败: %v", err)
	}
	permit, err := svc.RemoveGrounding(ctx, g.ID, g.Version, "张三")
	if err != nil {
		t.Fatalf("撤除接地失败: %v", err)
	}
	_ = b
	// 超过许可有效期（30 分钟）。
	clk.Advance(31 * time.Minute)
	if err := jobs.ScanPermitExpiry(ctx, &jobs.Deps{DB: db, Clock: clk}); err != nil {
		t.Fatalf("扫描失败: %v", err)
	}
	p2, _ := db.Repos().GetPermit(ctx, permit.ID)
	if p2.Status != domain.PermitStatusExpired {
		t.Fatalf("许可应为 expired，实际 %s", p2.Status)
	}
}

// TestScanWindowExpiring 天窗临期扫描去重。
func TestScanWindowExpiring(t *testing.T) {
	db, clk, _, svc := newDeps(t)
	ctx := context.Background()
	win, _, _ := buildActiveChain(t, db, clk, svc)

	// 推进到窗口结束前 30 分钟内。
	win2, _ := db.Repos().GetWindow(ctx, win.ID)
	remaining := win2.EndAt - clk.Now().UnixMilli()
	clk.Advance(time.Duration(remaining-20*60*1000) * time.Millisecond)

	scanner := jobs.ScanWindowExpiring(30 * 60 * 1000)
	if err := scanner(ctx, &jobs.Deps{DB: db, Clock: clk}); err != nil {
		t.Fatalf("扫描失败: %v", err)
	}
	exists, _ := db.Repos().NotificationExists(ctx, domain.JobTypeWindowExpiring, domain.EntityWindow, win.ID)
	if !exists {
		t.Fatal("临期窗口应产生告警")
	}
	// 再次扫描不重复告警。
	if err := scanner(ctx, &jobs.Deps{DB: db, Clock: clk}); err != nil {
		t.Fatalf("扫描失败: %v", err)
	}
	notes, err := db.Repos().ListNotifications(ctx, domain.JobTypeWindowExpiring, 0, 10)
	if err != nil {
		t.Fatalf("查询告警失败: %v", err)
	}
	if len(notes) != 1 {
		t.Fatalf("告警应去重为 1 条，实际 %d 条", len(notes))
	}
}

// TestScanGroundingExpiring 接地临期扫描。
func TestScanGroundingExpiring(t *testing.T) {
	db, clk, _, svc := newDeps(t)
	ctx := context.Background()
	_, _, g := buildActiveChain(t, db, clk, svc)
	// 推进到接地失效前 30 分钟内（有效期 60 分钟）。
	clk.Advance(35 * time.Minute)
	scanner := jobs.ScanGroundingExpiring(30)
	if err := scanner(ctx, &jobs.Deps{DB: db, Clock: clk}); err != nil {
		t.Fatalf("扫描失败: %v", err)
	}
	exists, _ := db.Repos().NotificationExists(ctx, "grounding_expiring", domain.EntityGrounding, g.ID)
	if !exists {
		t.Fatal("临期接地应产生告警")
	}
}
