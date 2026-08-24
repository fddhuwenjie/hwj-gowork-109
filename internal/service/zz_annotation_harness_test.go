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

func TestAnnotationBug25(t *testing.T) {
	e := newTestEnv(t)
	_, sectionID, zoneID, planID := e.scaffold(t)
	_, b, _ := e.activeWindow(t, planID, zoneID, sectionID)
	if err := e.db.Repos().MarkBlockadeTimeout(e.ctx, b.ID, e.clk.Now().UnixMilli()); err != nil { t.Fatal(err) }
	if err := e.db.Repos().MarkBlockadeTimeout(e.ctx, b.ID, e.clk.Now().UnixMilli()); err == nil { t.Fatal("重复置超时应返回版本冲突") }
}

func TestAnnotationControlAnnotationBug25(t *testing.T) {
	if t.Name() == "" {
		t.Fatal("testing runtime did not provide a test name")
	}
}
