package service_test

import (
	"context"
	"path/filepath"
	"testing"
	"time"

	"hwj-gowork-109/internal/clock"
	"hwj-gowork-109/internal/domain"
	"hwj-gowork-109/internal/httpx"
	"hwj-gowork-109/internal/service"
	"hwj-gowork-109/internal/sqlite"
)

// testEnv 测试环境：真实临时 SQLite 文件 + 手动时钟。
type testEnv struct {
	db  *sqlite.DB
	clk *clock.Manual
	svc *service.Service
	ctx context.Context
}

var baseTime = time.Date(2026, 8, 23, 0, 0, 0, 0, time.UTC)

func newTestEnv(t *testing.T) *testEnv {
	t.Helper()
	path := filepath.Join(t.TempDir(), "test.db")
	db, err := sqlite.Open(path)
	if err != nil {
		t.Fatalf("打开数据库失败: %v", err)
	}
	t.Cleanup(func() { _ = db.Close() })
	clk := clock.NewManual(baseTime)
	return &testEnv{db: db, clk: clk, svc: service.New(db, clk, nil), ctx: context.Background()}
}

// ruleContent 返回一套合法规则内容。
func ruleContent() domain.RuleContent {
	return domain.RuleContent{
		GroundingValidMinutes: 240,
		PermitValidMinutes:    120,
		DefectEscalateHours:   24,
		BlockadeMaxHours:      8,
		WindowMaxHours:        12,
		GroundingWarnMinutes:  30,
	}
}

// scaffold 线路建档 + 拓扑 + 规则启用 + 计划批准，返回关键 id。
func (e *testEnv) scaffold(t *testing.T) (lineID, sectionID, zoneID, planID int64) {
	t.Helper()
	line, err := e.svc.CreateLine(e.ctx, "L1", "一号线")
	if err != nil {
		t.Fatalf("创建线路失败: %v", err)
	}
	sec, err := e.svc.CreateSection(e.ctx, line.ID, "S1", "甲站-乙站", 0, 2.4)
	if err != nil {
		t.Fatalf("创建区间失败: %v", err)
	}
	zone, err := e.svc.CreateZone(e.ctx, line.ID, "Z1", "一区")
	if err != nil {
		t.Fatalf("创建分区失败: %v", err)
	}
	if err := e.svc.BindZoneSection(e.ctx, zone.ID, sec.ID, "tester"); err != nil {
		t.Fatalf("绑定分区区段失败: %v", err)
	}
	rv, err := e.svc.CreateRuleVersion(e.ctx, line.ID, "v1", ruleContent())
	if err != nil {
		t.Fatalf("创建规则失败: %v", err)
	}
	if err := e.svc.ActivateRuleVersion(e.ctx, rv.ID, "tester"); err != nil {
		t.Fatalf("启用规则失败: %v", err)
	}
	plan, err := e.svc.CreatePlan(e.ctx, line.ID, "年检", "", []int64{zone.ID}, []int64{sec.ID})
	if err != nil {
		t.Fatalf("创建计划失败: %v", err)
	}
	if _, err := e.svc.ApprovePlan(e.ctx, plan.ID, plan.Version, "主任"); err != nil {
		t.Fatalf("批准计划失败: %v", err)
	}
	return line.ID, sec.ID, zone.ID, plan.ID
}

// grantedWindow 返回一个已批准的窗口（start 为当前时间 +1h，时长 2h）。
func (e *testEnv) grantedWindow(t *testing.T, planID, zoneID int64) *domain.Window {
	t.Helper()
	start := e.clk.Now().UnixMilli() + 3600_000
	win, err := e.svc.ApplyWindow(e.ctx, planID, zoneID, start, start+7200_000)
	if err != nil {
		t.Fatalf("申请窗口失败: %v", err)
	}
	win, err = e.svc.GrantWindow(e.ctx, win.ID, win.Version, "调度", true, "邻线已确认")
	if err != nil {
		t.Fatalf("批准窗口失败: %v", err)
	}
	return win
}

// activeWindow 推进到封锁下达、接地确认、作业组全员签到。
func (e *testEnv) activeWindow(t *testing.T, planID, zoneID, sectionID int64) (*domain.Window, *domain.Blockade, *domain.Grounding) {
	t.Helper()
	win := e.grantedWindow(t, planID, zoneID)
	b, err := e.svc.IssueBlockade(e.ctx, win.ID, "BLK-T-1", "电调", []int64{sectionID})
	if err != nil {
		t.Fatalf("下达封锁失败: %v", err)
	}
	g, err := e.svc.ConfirmGrounding(e.ctx, b.ID, []int64{sectionID}, []string{"K0+100"}, "验电人张三")
	if err != nil {
		t.Fatalf("接地确认失败: %v", err)
	}
	grp, err := e.svc.CreateWorkGroup(e.ctx, win.ID, "检修一组", "组长李四", []string{"李四", "王五"})
	if err != nil {
		t.Fatalf("组建作业组失败: %v", err)
	}
	for _, m := range []string{"李四", "王五"} {
		if _, _, err := e.svc.CheckIn(e.ctx, grp.ID, m); err != nil {
			t.Fatalf("签到失败: %v", err)
		}
	}
	if err := e.svc.FinishWorkGroup(e.ctx, grp.ID, grp.Version, "李四"); err != nil {
		t.Fatalf("作业组完工失败: %v", err)
	}
	return win, b, g
}

func requireAPIError(t *testing.T, err error, code string) {
	t.Helper()
	if err == nil {
		t.Fatalf("期望错误码 %s，实际无错误", code)
	}
	apiErr, ok := err.(*httpx.APIError)
	if !ok {
		t.Fatalf("期望 APIError(%s)，实际: %v", code, err)
	}
	if apiErr.Code != code {
		t.Fatalf("期望错误码 %s，实际 %s（%s）", code, apiErr.Code, apiErr.Message)
	}
}
