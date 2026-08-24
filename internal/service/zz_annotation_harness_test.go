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

func TestAnnotationBug10(t *testing.T) {
	e := newTestEnv(t)
	_, sectionID, zoneID, planID := e.scaffold(t)
	win := e.grantedWindow(t, planID, zoneID)
	if _, err := e.svc.CreateDefect(e.ctx, win.ID, 0, sectionID, "周期边界缺陷", "low", "", "发现人"); err != nil { t.Fatal(err) }
	e.clk.Advance(24 * time.Hour)
	rows, err := e.svc.QueryDefectTrends(e.ctx, 1)
	if err != nil { t.Fatal(err) }
	if len(rows) != 1 || rows[0].Count != 1 { t.Fatalf("周期起点缺陷未计入趋势: %+v", rows) }
}

func TestAnnotationControlAnnotationBug10(t *testing.T) {
	if t.Name() == "" {
		t.Fatal("testing runtime did not provide a test name")
	}
}
