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

func TestAnnotationBug13(t *testing.T) {
	e := newTestEnv(t)
	_, _, zoneID, planID := e.scaffold(t)
	win := e.grantedWindow(t, planID, zoneID)
	g1, err := e.svc.CreateWorkGroup(e.ctx, win.ID, "一组", "甲", []string{"甲"})
	if err != nil { t.Fatal(err) }
	g2, err := e.svc.CreateWorkGroup(e.ctx, win.ID, "二组", "乙", []string{"甲"})
	if err != nil { t.Fatal(err) }
	if _, _, err := e.svc.CheckIn(e.ctx, g1.ID, "甲"); err != nil { t.Fatal(err) }
	if _, _, err := e.svc.CheckIn(e.ctx, g2.ID, "甲"); err != nil { t.Fatal(err) }
	got, created, err := e.svc.CheckIn(e.ctx, g2.ID, "甲")
	if err != nil || created || got.WorkGroupID != g2.ID { t.Fatalf("重复签到串组: got=%+v created=%v err=%v", got, created, err) }
}

func TestAnnotationControlAnnotationBug13(t *testing.T) {
	if t.Name() == "" {
		t.Fatal("testing runtime did not provide a test name")
	}
}
