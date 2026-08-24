package jobs_test

import (
	"context"
	"testing"
	"time"

	"hwj-gowork-109/internal/domain"
	"hwj-gowork-109/internal/jobs"
)

// TestDefectEscalationBoundaryAtDue 缺陷升级边界：due_at 恰好等于扫描时刻时仍处于
// 最后一刻处理窗口，扫描不得升级（必须严格超过 due_at 才升级）。
func TestDefectEscalationBoundaryAtDue(t *testing.T) {
	db, clk, _, svc := newDeps(t)
	ctx := context.Background()
	win, _, _ := buildActiveChain(t, db, clk, svc)
	secID := int64(1)
	d, err := svc.CreateDefect(ctx, win.ID, 0, secID, "螺栓松动", "low", "", "王五")
	if err != nil {
		t.Fatalf("登记缺陷失败: %v", err)
	}
	// 推进到恰好等于升级时限（DefectEscalateHours=1 => 1 小时），
	// 此时 due_at 与扫描时刻相等。
	clk.Advance(1 * time.Hour)
	if now, due := clk.Now().UnixMilli(), d.DueAt; now != due {
		t.Fatalf("前置条件不满足：now=%d 与 due_at=%d 应相等", now, due)
	}

	if err := jobs.ScanDefectEscalation(1)(ctx, &jobs.Deps{DB: db, Clock: clk}); err != nil {
		t.Fatalf("扫描失败: %v", err)
	}
	d2, _ := db.Repos().GetDefect(ctx, d.ID)
	if d2.Level != domain.DefectLevelLow || d2.Escalations != 0 {
		t.Fatalf("due_at 等于扫描时刻时缺陷不应升级，实际 level=%s escalations=%d", d2.Level, d2.Escalations)
	}

	// 再过 1 毫秒即严格超过 due_at，扫描应升级，确认边界两侧语义一致。
	clk.Advance(1 * time.Millisecond)
	if err := jobs.ScanDefectEscalation(1)(ctx, &jobs.Deps{DB: db, Clock: clk}); err != nil {
		t.Fatalf("扫描失败: %v", err)
	}
	d3, _ := db.Repos().GetDefect(ctx, d.ID)
	if d3.Level != domain.DefectLevelMedium || d3.Escalations != 1 {
		t.Fatalf("超过 due_at 后缺陷应升级为 medium 且次数为 1，实际 %s/%d", d3.Level, d3.Escalations)
	}
}
