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

func TestAnnotationBug05(t *testing.T) {
	e := newTestEnv(t)
	_, _, zoneID, planID := e.scaffold(t)
	start := e.clk.Now().UnixMilli() + 3600_000
	win, err := e.svc.ApplyWindow(e.ctx, planID, zoneID, start, start+7200_000)
	if err != nil { t.Fatal(err) }
	if _, err := e.svc.GrantWindow(e.ctx, win.ID, win.Version, "调度", true, "邻线已确认"); err != nil { t.Fatal(err) }
	e.clk.Advance(3*time.Hour)
	rows, err := e.svc.QueryUnopenedSections(e.ctx, 1)
	if err != nil { t.Fatal(err) }
	if len(rows) != 1 || rows[0].WindowID != win.ID { t.Fatalf("horizon 边界窗口被遗漏: %+v", rows) }
}

func TestAnnotationControlAnnotationBug05(t *testing.T) {
	if t.Name() == "" {
		t.Fatal("testing runtime did not provide a test name")
	}
}
