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

func TestAnnotationBug27(t *testing.T) {
	e := newTestEnv(t)
	_, sectionID, zoneID, planID := e.scaffold(t)
	win, _, _ := e.activeWindow(t, planID, zoneID, sectionID)
	pr, err := e.svc.ApplyPowerRequest(e.ctx, win.ID, "申请人")
	if err != nil { t.Fatal(err) }
	if err := e.svc.ApprovePowerRequest(e.ctx, pr.ID, pr.Version, "复核人"); err != nil { t.Fatal(err) }
	rows, err := e.svc.ListPowerRequests(e.ctx, sqlite.PowerRequestFilter{Status: domain.PowerRequestStatusApproved}, 0, 10)
	if err != nil || len(rows) != 1 || rows[0].ID != pr.ID { t.Fatalf("approved 申请筛选错误: %+v err=%v", rows, err) }
}

func TestAnnotationControlAnnotationBug27(t *testing.T) {
	if t.Name() == "" {
		t.Fatal("testing runtime did not provide a test name")
	}
}
