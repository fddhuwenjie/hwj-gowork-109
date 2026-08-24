package service_test

import (
	"testing"

	"hwj-gowork-109/internal/domain"
	"hwj-gowork-109/internal/sqlite"
)

// TestListPlansLineAndStatusFilter 验证按线路 + approved 状态查询时，两个筛选维度必须同时生效，
// 不得混入其他线路的已批准计划。
//
// 复现异常：ListPlans 的 line_id 分支误写成 status=? 并绑定 f.Status，
// 导致同时指定线路与状态时 WHERE 变成 status=? AND status=?，
// line_id 完全失效，其他线路的已批准计划被混入当前线路。
func TestListPlansLineAndStatusFilter(t *testing.T) {
	e := newTestEnv(t)

	// 线路一：一个已批准计划（scaffold 已批准）。
	line1ID, _, zone1ID, plan1ID := e.scaffold(t)
	_ = zone1ID

	// 线路二：另建一条已批准计划，确认不会泄露到线路一。
	line2, err := e.svc.CreateLine(e.ctx, "L2", "二号线")
	if err != nil {
		t.Fatalf("创建线路二失败: %v", err)
	}
	sec2, err := e.svc.CreateSection(e.ctx, line2.ID, "S2", "丙站-丁站", 0, 3.0)
	if err != nil {
		t.Fatalf("创建区间二失败: %v", err)
	}
	zone2, err := e.svc.CreateZone(e.ctx, line2.ID, "Z2", "二区")
	if err != nil {
		t.Fatalf("创建分区二失败: %v", err)
	}
	if err := e.svc.BindZoneSection(e.ctx, zone2.ID, sec2.ID, "tester"); err != nil {
		t.Fatalf("绑定分区区段失败: %v", err)
	}
	rv2, err := e.svc.CreateRuleVersion(e.ctx, line2.ID, "v1", ruleContent())
	if err != nil {
		t.Fatalf("创建规则二失败: %v", err)
	}
	if err := e.svc.ActivateRuleVersion(e.ctx, rv2.ID, "tester"); err != nil {
		t.Fatalf("启用规则二失败: %v", err)
	}
	plan2, err := e.svc.CreatePlan(e.ctx, line2.ID, "二号线年检", "",
		[]int64{zone2.ID}, []int64{sec2.ID})
	if err != nil {
		t.Fatalf("创建计划二失败: %v", err)
	}
	if _, err := e.svc.ApprovePlan(e.ctx, plan2.ID, plan2.Version, "主任"); err != nil {
		t.Fatalf("批准计划二失败: %v", err)
	}

	// 按线路一 + approved 状态查询：应仅返回 plan1，不得混入 plan2。
	got, err := e.svc.ListPlans(e.ctx, sqlite.PlanFilter{
		LineID: line1ID,
		Status: domain.PlanStatusApproved,
	}, 0, 50)
	if err != nil {
		t.Fatalf("查询计划失败: %v", err)
	}
	if len(got) != 1 {
		t.Fatalf("线路一 approved 计划应仅 1 条，实际 %d 条（疑似混入其他线路）", len(got))
	}
	if got[0].ID != plan1ID {
		t.Fatalf("应为计划 %d，实际 %d", plan1ID, got[0].ID)
	}
	if got[0].LineID != line1ID {
		t.Fatalf("返回计划不属于线路 %d，实际线路 %d", line1ID, got[0].LineID)
	}

	// 交叉验证：按线路二查询同样只返回 plan2。
	got2, err := e.svc.ListPlans(e.ctx, sqlite.PlanFilter{
		LineID: line2.ID,
		Status: domain.PlanStatusApproved,
	}, 0, 50)
	if err != nil {
		t.Fatalf("查询计划二失败: %v", err)
	}
	if len(got2) != 1 || got2[0].ID != plan2.ID {
		t.Fatalf("线路二 approved 计划应仅含计划 %d，实际 %v", plan2.ID, got2)
	}
}
