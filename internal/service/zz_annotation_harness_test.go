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

func TestAnnotationBug15(t *testing.T) {
	e := newTestEnv(t)
	_, sectionID, zoneID, planID := e.scaffold(t)
	win := e.grantedWindow(t, planID, zoneID)
	d, err := e.svc.CreateDefect(e.ctx, win.ID, 0, sectionID, "需升级", "low", "", "发现人")
	if err != nil { t.Fatal(err) }
	if err := e.svc.StartDefect(e.ctx, d.ID, d.Version, "处理人"); err != nil { t.Fatal(err) }
	if err := e.db.Repos().EscalateDefect(e.ctx, d.ID, domain.DefectLevelHigh, e.clk.Now().UnixMilli()+3600_000, e.clk.Now().UnixMilli()); err != nil { t.Fatalf("processing 缺陷应可升级: %v", err) }
}

func TestAnnotationControlAnnotationBug15(t *testing.T) {
	if t.Name() == "" {
		t.Fatal("testing runtime did not provide a test name")
	}
}
