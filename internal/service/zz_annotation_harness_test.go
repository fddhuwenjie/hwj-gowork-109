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

func TestAnnotationBug12(t *testing.T) {
	e := newTestEnv(t)
	_, _, zoneID, planID := e.scaffold(t)
	win := e.grantedWindow(t, planID, zoneID)
	g, err := e.svc.CreateWorkGroup(e.ctx, win.ID, "预备组", "组长", []string{"组长"})
	if err != nil { t.Fatal(err) }
	if g.Status != domain.WorkGroupStatusFormed { t.Fatalf("granted 窗口作业组应为 formed，实际 %s", g.Status) }
}

func TestAnnotationControlAnnotationBug12(t *testing.T) {
	if t.Name() == "" {
		t.Fatal("testing runtime did not provide a test name")
	}
}
