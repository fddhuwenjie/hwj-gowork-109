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

func TestAnnotationBug19(t *testing.T) {
	e := newTestEnv(t)
	line1, err := e.svc.CreateLine(e.ctx, "L1", "一号线")
	if err != nil { t.Fatal(err) }
	line2, err := e.svc.CreateLine(e.ctx, "L2", "二号线")
	if err != nil { t.Fatal(err) }
	r1, _ := e.svc.CreateRuleVersion(e.ctx, line1.ID, "v1", ruleContent())
	r2, _ := e.svc.CreateRuleVersion(e.ctx, line2.ID, "v1", ruleContent())
	if err := e.svc.ActivateRuleVersion(e.ctx, r1.ID, "甲"); err != nil { t.Fatal(err) }
	if err := e.svc.ActivateRuleVersion(e.ctx, r2.ID, "乙"); err != nil { t.Fatal(err) }
	r3, _ := e.svc.CreateRuleVersion(e.ctx, line1.ID, "v2", ruleContent())
	if err := e.svc.ActivateRuleVersion(e.ctx, r3.ID, "甲"); err != nil { t.Fatal(err) }
	active, err := e.db.Repos().ActiveRuleVersion(e.ctx, line2.ID)
	if err != nil || active.ID != r2.ID { t.Fatalf("跨线路规则被退役: %+v err=%v", active, err) }
}

func TestAnnotationControlAnnotationBug19(t *testing.T) {
	if t.Name() == "" {
		t.Fatal("testing runtime did not provide a test name")
	}
}
