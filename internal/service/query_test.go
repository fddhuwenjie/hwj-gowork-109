package service_test

import (
	"testing"
	"time"

	"hwj-gowork-109/internal/domain"
)

// TestQueryUnopenedSectionsPermitExpiryBoundary 复现：当开通许可的到期时刻恰好等于
// 天窗结束时刻时，值班查询（QueryUnopenedSections）误把仍有效的许可视为已经失效，
// 进而把已取得许可的区间报告为"未开通"。
//
// 预期语义：到期瞬间仍属于有效许可区间 [issued_at, expires_at]，且许可有效性边界必须
// 与窗口状态边界一致（窗口在 end_at == now 时仍视为进行中，许可在 expires_at == now
// 时亦应视为有效）。这与 ExpiredPermits 使用 expires_at < now（到期瞬间尚未过期）一致。
func TestQueryUnopenedSectionsPermitExpiryBoundary(t *testing.T) {
	e := newTestEnv(t)
	_, sectionID, zoneID, planID := e.scaffold(t)
	win, _, _ := e.activeWindow(t, planID, zoneID, sectionID)

	// 送电申请并复核通过（签发许可的前置条件）。
	pr, err := e.svc.ApplyPowerRequest(e.ctx, win.ID, "李四")
	if err != nil {
		t.Fatalf("送电申请失败: %v", err)
	}
	if err := e.svc.ApprovePowerRequest(e.ctx, pr.ID, pr.Version, "周八"); err != nil {
		t.Fatalf("送电复核失败: %v", err)
	}

	// 构造许可到期时刻恰好等于天窗结束时刻：业务上期望许可有效期覆盖到窗口结束。
	// 正常 RemoveGrounding 流程会同时把窗口关闭（从而脱离值班查询范围），此处直接
	// 签发许可以隔离复现边界异常本身。
	now := e.clk.Now().UnixMilli()
	permit := &domain.Permit{
		PowerRequestID: pr.ID,
		WindowID:       win.ID,
		SectionIDsJSON: domain.EncodeIDs([]int64{sectionID}),
		IssuedBy:       "张三",
		IssuedAt:       now,
		ExpiresAt:      win.EndAt,
		CreatedAt:      now,
	}
	if _, err := e.db.Repos().CreatePermit(e.ctx, permit); err != nil {
		t.Fatalf("签发许可失败: %v", err)
	}

	// 推进到许可到期瞬间 == 窗口结束瞬间。
	e.clk.Set(time.UnixMilli(win.EndAt))
	queryNow := e.clk.Now().UnixMilli()
	if queryNow != permit.ExpiresAt || queryNow != win.EndAt {
		t.Fatalf("时间未对齐: now=%d expires=%d end=%d", queryNow, permit.ExpiresAt, win.EndAt)
	}

	// 根因断言：到期瞬间许可仍为 issued 且 expires_at == now，应出现在有效许可集合中。
	valid, err := e.db.Repos().ValidPermitWindowIDs(e.ctx, queryNow)
	if err != nil {
		t.Fatalf("查询有效许可失败: %v", err)
	}
	if !valid[win.ID] {
		t.Fatalf("到期瞬间许可应仍有效，ValidPermitWindowIDs 应包含窗口 %d", win.ID)
	}

	// 一致性断言：到期瞬间尚未过期（ExpiredPermits 使用 expires_at < now）。
	expired, err := e.db.Repos().ExpiredPermits(e.ctx, queryNow)
	if err != nil {
		t.Fatalf("查询过期许可失败: %v", err)
	}
	for _, p := range expired {
		if p.ID == permit.ID {
			t.Fatalf("到期瞬间许可不应已被视为过期: permit=%d", permit.ID)
		}
	}

	// 症状断言：到期瞬间不应把已取得许可的区间报告为"未开通"。
	items, err := e.svc.QueryUnopenedSections(e.ctx, 120)
	if err != nil {
		t.Fatalf("值班查询失败: %v", err)
	}
	for _, it := range items {
		if it.WindowID == win.ID {
			t.Fatalf("许可到期瞬间 == 窗口结束瞬间时不应报告未开通，但查询返回了窗口 %d: %s",
				win.ID, it.Reason)
		}
	}
}
