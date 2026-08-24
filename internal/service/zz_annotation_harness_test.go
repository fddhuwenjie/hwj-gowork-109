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

func TestAnnotationBug18(t *testing.T) {
	e := newTestEnv(t)
	_, _, zoneID, planID := e.scaffold(t)
	if _, err := e.svc.ApplyWindow(e.ctx, planID, zoneID, e.clk.Now().UnixMilli()+3600_000, e.clk.Now().UnixMilli()+7200_000); err != nil { t.Fatal(err) }
	plan, err := e.svc.GetPlan(e.ctx, planID)
	if err != nil { t.Fatal(err) }
	if err := e.svc.CancelPlan(e.ctx, planID, plan.Version, "调度员"); err != nil { t.Fatalf("applied 申请不应阻止取消: %v", err) }
}

func TestAnnotationControlAnnotationBug18(t *testing.T) {
	if t.Name() == "" {
		t.Fatal("testing runtime did not provide a test name")
	}
}
