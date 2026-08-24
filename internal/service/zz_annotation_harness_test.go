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

func TestAnnotationBug17(t *testing.T) {
	e := newTestEnv(t)
	_, sectionID, zoneID, planID := e.scaffold(t)
	win := e.grantedWindow(t, planID, zoneID)
	d, err := e.svc.CreateDefect(e.ctx, win.ID, 0, sectionID, "已关闭缺陷", "low", "", "发现人")
	if err != nil { t.Fatal(err) }
	if err := e.svc.StartDefect(e.ctx, d.ID, d.Version, "处理人"); err != nil { t.Fatal(err) }
	d, _ = e.svc.GetDefect(e.ctx, d.ID)
	if _, err := e.svc.CloseDefect(e.ctx, d.ID, d.Version, "组长", service.RetestInput{Result: domain.RetestResultPassed, TestedBy: "复测人", TestedAt: e.clk.Now().UnixMilli()}); err != nil { t.Fatal(err) }
	late, err := e.svc.SubmitRetest(e.ctx, d.ID, domain.RetestResultFailed, "补测", "复测人", e.clk.Now().UnixMilli())
	if err != nil || !late.Late { t.Fatalf("关闭缺陷补测应为 late: %+v err=%v", late, err) }
}

func TestAnnotationControlAnnotationBug17(t *testing.T) {
	if t.Name() == "" {
		t.Fatal("testing runtime did not provide a test name")
	}
}
