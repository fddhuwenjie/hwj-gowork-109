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

func TestAnnotationBug22(t *testing.T) {
	e := newTestEnv(t)
	line, err := e.svc.CreateLine(e.ctx, "L1", "一号线")
	if err != nil { t.Fatal(err) }
	if _, err := e.svc.CreateSection(e.ctx, line.ID, "S0", "零长度", 2.0, 2.0); err == nil { t.Fatal("零长度区段应被拒绝") }
}

func TestAnnotationControlAnnotationBug22(t *testing.T) {
	if t.Name() == "" {
		t.Fatal("testing runtime did not provide a test name")
	}
}
