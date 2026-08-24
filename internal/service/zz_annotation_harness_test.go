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

func TestAnnotationBug20(t *testing.T) {
	e := newTestEnv(t)
	lineID, _, _, planID := e.scaffold(t)
	rows, err := e.svc.ListPlans(e.ctx, sqlite.PlanFilter{LineID: lineID + 999, Status: domain.PlanStatusApproved}, 0, 10)
	if err != nil { t.Fatal(err) }
	if len(rows) != 0 { t.Fatalf("线路筛选混入其他线路计划 %d: %+v", planID, rows) }
}

func TestAnnotationControlAnnotationBug20(t *testing.T) {
	if t.Name() == "" {
		t.Fatal("testing runtime did not provide a test name")
	}
}
