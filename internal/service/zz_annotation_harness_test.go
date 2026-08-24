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

func TestAnnotationBug21(t *testing.T) {
	e := newTestEnv(t)
	a, err := e.svc.CreateLine(e.ctx, "L1", "一号线")
	if err != nil { t.Fatal(err) }
	b, err := e.svc.CreateLine(e.ctx, "L2", "二号线")
	if err != nil { t.Fatal(err) }
	if err := e.svc.AddAdjacency(e.ctx, a.ID, b.ID, "调度"); err != nil { t.Fatal(err) }
	ids, err := e.svc.AdjacentLineIDs(e.ctx, b.ID)
	if err != nil || len(ids) != 1 || ids[0] != a.ID { t.Fatalf("反向邻线缺失: %+v err=%v", ids, err) }
}

func TestAnnotationControlAnnotationBug21(t *testing.T) {
	if t.Name() == "" {
		t.Fatal("testing runtime did not provide a test name")
	}
}
