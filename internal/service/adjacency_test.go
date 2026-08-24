package service_test

import (
	"testing"
)

// TestAdjacencyBidirectional 复现邻线关系单向保存的缺陷。
//
// 现象：调用 AddAdjacency(L1, L2) 后，从 L1 能查到 L2，但从 L2 反向查询为空。
// 后果：邻线影响校核只从发起线路一侧看到邻线，反向线路的窗口会漏掉一条受影响邻线。
// 邻线关系必须双向保存，反向查询也应能查到发起线路。
func TestAdjacencyBidirectional(t *testing.T) {
	e := newTestEnv(t)
	l1, err := e.svc.CreateLine(e.ctx, "L1", "一号线")
	if err != nil {
		t.Fatalf("创建线路 L1 失败: %v", err)
	}
	l2, err := e.svc.CreateLine(e.ctx, "L2", "二号线")
	if err != nil {
		t.Fatalf("创建线路 L2 失败: %v", err)
	}

	// 从 L1 发起：L1 -> L2。
	if err := e.svc.AddAdjacency(e.ctx, l1.ID, l2.ID, "拓扑员"); err != nil {
		t.Fatalf("添加邻线关系失败: %v", err)
	}

	// 正向：发起线路应能查到邻线。
	forward, err := e.svc.AdjacentLineIDs(e.ctx, l1.ID)
	if err != nil {
		t.Fatalf("正向查询邻线失败: %v", err)
	}
	if !containsID(forward, l2.ID) {
		t.Fatalf("发起线路 L1 应能查到邻线 L2，实际 %v", forward)
	}

	// 反向：邻线也应能查到发起线路。这是当前缺陷所在。
	reverse, err := e.svc.AdjacentLineIDs(e.ctx, l2.ID)
	if err != nil {
		t.Fatalf("反向查询邻线失败: %v", err)
	}
	if !containsID(reverse, l1.ID) {
		t.Fatalf("邻线 L2 反向应能查到发起线路 L1，实际 %v；邻线关系必须双向保存", reverse)
	}
}

// TestAdjacencyBidirectionalImpact 邻线影响校核必须从两侧都能感知到邻线。
//
// 当 L2 的窗口受 L1 影响时，若邻线关系只存了正向（L1->L2），
// 则 L2 的窗口快照里 AdjacentLines 为空，邻线影响校核被悄悄跳过，
// 漏掉一条受影响线路。本用例校验反向线路的窗口能正确捕获邻线。
func TestAdjacencyBidirectionalImpact(t *testing.T) {
	e := newTestEnv(t)

	// 两条线路各自完成拓扑建档与规则启用。
	l1, _ := e.svc.CreateLine(e.ctx, "L1", "一号线")
	l2, _ := e.svc.CreateLine(e.ctx, "L2", "二号线")

	// 仅从 L1 发起邻线关系：L1 -> L2。
	if err := e.svc.AddAdjacency(e.ctx, l1.ID, l2.ID, "拓扑员"); err != nil {
		t.Fatalf("添加邻线关系失败: %v", err)
	}

	// L2 上建区段/分区/规则/计划。
	sec2, err := e.svc.CreateSection(e.ctx, l2.ID, "S2", "乙站-丙站", 0, 2.4)
	if err != nil {
		t.Fatalf("创建区间失败: %v", err)
	}
	zone2, err := e.svc.CreateZone(e.ctx, l2.ID, "Z2", "二区")
	if err != nil {
		t.Fatalf("创建分区失败: %v", err)
	}
	if err := e.svc.BindZoneSection(e.ctx, zone2.ID, sec2.ID, "tester"); err != nil {
		t.Fatalf("绑定失败: %v", err)
	}
	rv2, err := e.svc.CreateRuleVersion(e.ctx, l2.ID, "v1", ruleContent())
	if err != nil {
		t.Fatalf("创建规则失败: %v", err)
	}
	if err := e.svc.ActivateRuleVersion(e.ctx, rv2.ID, "tester"); err != nil {
		t.Fatalf("启用规则失败: %v", err)
	}
	plan2, err := e.svc.CreatePlan(e.ctx, l2.ID, "二号线年检", "", []int64{zone2.ID}, []int64{sec2.ID})
	if err != nil {
		t.Fatalf("创建计划失败: %v", err)
	}
	if _, err := e.svc.ApprovePlan(e.ctx, plan2.ID, plan2.Version, "主任"); err != nil {
		t.Fatalf("批准计划失败: %v", err)
	}

	// 申请 L2 的窗口：窗口应把反向邻线 L1 记入受影响邻线集合。
	start := e.clk.Now().UnixMilli() + 3600_000
	win, err := e.svc.ApplyWindow(e.ctx, plan2.ID, zone2.ID, start, start+7200_000)
	if err != nil {
		t.Fatalf("申请窗口失败: %v", err)
	}
	adjacent := win.AdjacentLineIDs()
	if !containsID(adjacent, l1.ID) {
		t.Fatalf("L2 窗口应把反向邻线 L1 记入受影响邻线集合，实际 %v", adjacent)
	}

	// 存在受影响邻线时，未完成邻线影响校核不得批准。
	if _, err := e.svc.GrantWindow(e.ctx, win.ID, win.Version, "调度", false, ""); err == nil {
		t.Fatal("存在受影响邻线却未完成影响校核时，窗口不应被批准")
	} else {
		requireAPIError(t, err, "rule_violation")
	}
	// 完成影响校核后方可批准。
	if _, err := e.svc.GrantWindow(e.ctx, win.ID, win.Version, "调度", true, "邻线已确认"); err != nil {
		t.Fatalf("完成影响校核后应可批准窗口: %v", err)
	}
}

func containsID(ids []int64, want int64) bool {
	for _, id := range ids {
		if id == want {
			return true
		}
	}
	return false
}
