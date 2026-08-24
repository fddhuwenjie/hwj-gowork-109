package service_test

import (
	"testing"

	"hwj-gowork-109/internal/domain"
	"hwj-gowork-109/internal/service"
)

// TestUnopenedSectionsFrozenScope 临近发车仍未开通区间查询必须使用计划批准时冻结的影响区段快照，
// 而非分区当前的绑定集合。计划批准后再绑定的区段不得污染查询结果，否则报告不再代表批准时冻结的影响范围。
func TestUnopenedSectionsFrozenScope(t *testing.T) {
	e := newTestEnv(t)
	lineID, sectionID, zoneID, planID := e.scaffold(t)

	// 计划批准后再创建一个区段并绑定到该供电分区（计划冻结集合不含它）。
	sec2, err := e.svc.CreateSection(e.ctx, lineID, "S2", "乙站-丙站", 2.4, 5.0)
	if err != nil {
		t.Fatalf("创建区间失败: %v", err)
	}
	if err := e.svc.BindZoneSection(e.ctx, zoneID, sec2.ID, "tester"); err != nil {
		t.Fatalf("绑定分区区段失败: %v", err)
	}

	// 构造一个即将结束、且尚未取得有效开通许可的窗口。
	now := e.clk.Now().UnixMilli()
	start := now
	end := now + 60*60*1000 // 60 分钟后结束，落在 120 分钟查询窗口内
	win, err := e.svc.ApplyWindow(e.ctx, planID, zoneID, start, end)
	if err != nil {
		t.Fatalf("申请窗口失败: %v", err)
	}
	if _, err := e.svc.GrantWindow(e.ctx, win.ID, win.Version, "调度", false, ""); err != nil {
		t.Fatalf("批准窗口失败: %v", err)
	}

	items, err := e.svc.QueryUnopenedSections(e.ctx, 120)
	if err != nil {
		t.Fatalf("查询失败: %v", err)
	}
	var got *service.UnopenedSection
	for i := range items {
		if items[i].WindowID == win.ID {
			got = &items[i]
			break
		}
	}
	if got == nil {
		t.Fatalf("应返回该窗口的未开通区间项，实际 %d 项", len(items))
	}
	// 冻结快照仅含 sectionID；不得包含后来绑定的 sec2.ID。
	if len(got.SectionIDs) != 1 || got.SectionIDs[0] != sectionID {
		t.Fatalf("未开通区段应为冻结快照 [%d]，实际 %v", sectionID, got.SectionIDs)
	}
	if domain.ContainsID(got.SectionIDs, sec2.ID) {
		t.Fatalf("后来绑定的区段 %d 不应出现在冻结影响范围中", sec2.ID)
	}
}
