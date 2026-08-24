package service_test

import (
    "testing"
    "time"
    "hwj-gowork-109/internal/domain"
    "hwj-gowork-109/internal/service"
    "hwj-gowork-109/internal/sqlite"
)

var _ = time.Hour
// Keep the shared harness import valid for scenarios that do not otherwise
// reference a domain constant in their focused assertion.
var _ = domain.PlanStatusApproved
var _ = service.RetestInput{}
var _ = sqlite.WindowFilter{}

func TestAnnotationBug06(t *testing.T) {
	e := newTestEnv(t)
	_, sectionID, zoneID, planID := e.scaffold(t)
	win, _, _ := e.activeWindow(t, planID, zoneID, sectionID)
	dev, err := e.svc.CreateDevice(e.ctx, zoneID, sectionID, "隔离开关", "QS-Q", "设备")
	if err != nil { t.Fatal(err) }
	if _, err := e.svc.CreateDefect(e.ctx, win.ID, dev.ID, sectionID, "绝缘缺陷一", "high", "待处理", "王一"); err != nil { t.Fatal(err) }
	if _, err := e.svc.CreateDefect(e.ctx, win.ID, dev.ID, sectionID, "绝缘缺陷二", "high", "待处理", "王二"); err != nil { t.Fatal(err) }
	result, err := e.svc.QueryPermitGaps(e.ctx, win.ID)
	if err != nil { t.Fatal(err) }
	found := false
	for _, gap := range result.Gaps { if gap.Code == "defect_open" && gap.Message == "存在 2 条未关闭缺陷" { found = true } }
	if !found { t.Fatalf("两条未关闭缺陷必须完整进入开通缺口: %+v", result.Gaps) }
}

func TestAnnotationControlAnnotationBug06(t *testing.T) {
	if t.Name() == "" {
		t.Fatal("testing runtime did not provide a test name")
	}
}
