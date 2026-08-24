package service_test

import (
	"testing"
	"time"

	"hwj-gowork-109/internal/sqlite"
)

// TestQueryDefectTrendsBoundaryInclusive 重复缺陷趋势的统计区间起点应为闭区间，
// 与其他时间查询保持一致：当某条缺陷的 found_at 恰好等于统计周期起点 since 时，
// 趋势日报的数量必须与明细数量一致（计入该条），不得少算一条。
func TestQueryDefectTrendsBoundaryInclusive(t *testing.T) {
	e := newTestEnv(t)
	_, sectionID, zoneID, planID := e.scaffold(t)

	dev, err := e.svc.CreateDevice(e.ctx, zoneID, sectionID, "隔离开关", "QS-01", "隔离开关")
	if err != nil {
		t.Fatalf("登记设备失败: %v", err)
	}
	win := e.grantedWindow(t, planID, zoneID)

	// 缺陷在当前时钟 T0 登记，found_at = T0。
	if _, err := e.svc.CreateDefect(e.ctx, win.ID, dev.ID, sectionID, "定位器偏移", "medium", "", "王五"); err != nil {
		t.Fatalf("登记缺陷失败: %v", err)
	}
	sinceT := e.clk.Now().UnixMilli()

	// 推进 days 天，使 since = now - days*24h = T0（统计区间起点恰为登记时刻）。
	const days = int64(1)
	e.clk.Advance(time.Duration(days) * 24 * time.Hour)

	// 明细：found_at >= since 的缺陷（闭区间口径）。
	details, err := e.svc.ListDefects(e.ctx, sqlite.DefectFilter{}, 0, 100)
	if err != nil {
		t.Fatalf("查询缺陷明细失败: %v", err)
	}
	var detailCount int
	for _, d := range details {
		if d.FoundAt >= sinceT {
			detailCount++
		}
	}

	// 趋势日报：按设备+等级聚合 since 起的缺陷数量。
	rows, err := e.svc.QueryDefectTrends(e.ctx, days)
	if err != nil {
		t.Fatalf("查询缺陷趋势失败: %v", err)
	}
	var trendCount int
	for _, r := range rows {
		trendCount += r.Count
	}

	if trendCount != detailCount {
		t.Fatalf("趋势日报数量与明细不一致：趋势 %d，明细 %d（统计区间起点应闭区间计入 %d 时刻的记录）",
			trendCount, detailCount, sinceT)
	}
	if trendCount == 0 {
		t.Fatalf("趋势日报未计入统计周期起点的缺陷记录（found_at=%d == since），应至少为 1", sinceT)
	}
}
