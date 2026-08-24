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

func TestAnnotationBug04(t *testing.T) {
	e := newTestEnv(t)
	_, sectionID, zoneID, planID := e.scaffold(t)
	win, _, _ := e.activeWindow(t, planID, zoneID, sectionID)
	request, err := e.svc.ApplyPowerRequest(e.ctx, win.ID, "李四")
	if err != nil { t.Fatal(err) }
	if err := e.svc.RejectPowerRequest(e.ctx, request.ID, request.Version, "周八", "条件不足"); err != nil { t.Fatal(err) }
	current, err := e.svc.GetPowerRequest(e.ctx, request.ID)
	if err != nil { t.Fatal(err) }
	if err := e.svc.ApprovePowerRequest(e.ctx, request.ID, current.Version, "周八"); err == nil { t.Fatal("已驳回申请不应再次批准") }
}

func TestAnnotationControlAnnotationBug04(t *testing.T) {
	if t.Name() == "" {
		t.Fatal("testing runtime did not provide a test name")
	}
}
