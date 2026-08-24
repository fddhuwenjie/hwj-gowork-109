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

func TestAnnotationBug30(t *testing.T) {
	e := newTestEnv(t)
	_, sectionID, zoneID, planID := e.scaffold(t)
	win := e.grantedWindow(t, planID, zoneID)
	d, err := e.svc.CreateDefect(e.ctx, win.ID, 0, sectionID, "边界缺陷", "low", "", "发现人")
	if err != nil { t.Fatal(err) }
	rows, err := e.db.Repos().OverdueDefects(e.ctx, d.DueAt)
	if err != nil { t.Fatal(err) }
	if len(rows) != 0 { t.Fatalf("due_at 相等时不应逾期: %+v", rows) }
}

func TestAnnotationControlAnnotationBug30(t *testing.T) {
	if t.Name() == "" {
		t.Fatal("testing runtime did not provide a test name")
	}
}
