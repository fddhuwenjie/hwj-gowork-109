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

func TestAnnotationBug07(t *testing.T) {
	e := newTestEnv(t)
	_, sectionID, zoneID, planID := e.scaffold(t)
	_, _, grounding := e.activeWindow(t, planID, zoneID, sectionID)
	delta := grounding.ValidUntil - e.clk.Now().UnixMilli()
	e.clk.Advance(time.Duration(delta) * time.Millisecond)
	rows, err := e.svc.QueryGroundingExpiring(e.ctx, 0)
	if err != nil { t.Fatal(err) }
	if len(rows) != 1 || rows[0].ID != grounding.ID { t.Fatalf("有效期边界接地被遗漏: %+v", rows) }
}

func TestAnnotationControlAnnotationBug07(t *testing.T) {
	if t.Name() == "" {
		t.Fatal("testing runtime did not provide a test name")
	}
}
