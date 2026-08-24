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

func TestAnnotationBug24(t *testing.T) {
	e := newTestEnv(t)
	_, sectionID, zoneID, planID := e.scaffold(t)
	_, b, _ := e.activeWindow(t, planID, zoneID, sectionID)
	e.clk.Advance(time.Duration(b.LiftDeadlineAt-e.clk.Now().UnixMilli()) * time.Millisecond)
	rows, err := e.db.Repos().OverdueBlockades(e.ctx, e.clk.Now().UnixMilli())
	if err != nil { t.Fatal(err) }
	if len(rows) != 0 { t.Fatalf("期限相等时不应超时: %+v", rows) }
}

func TestAnnotationControlAnnotationBug24(t *testing.T) {
	if t.Name() == "" {
		t.Fatal("testing runtime did not provide a test name")
	}
}
