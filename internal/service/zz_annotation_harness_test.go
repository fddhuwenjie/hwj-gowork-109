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

func TestAnnotationBug09(t *testing.T) {
	e := newTestEnv(t)
	_, _, zoneID, planID := e.scaffold(t)
	base := e.clk.Now().UnixMilli() + 3600_000
	for _, shift := range []int64{0, 3600_000} {
		w := &domain.Window{PlanID: planID, ZoneID: zoneID, StartAt: base+shift, EndAt: base+shift+7200_000, CreatedAt: e.clk.Now().UnixMilli()}
		if _, err := e.db.Repos().CreateWindow(e.ctx, w); err != nil { t.Fatal(err) }
	}
	rows, err := e.svc.QueryZoneConflicts(e.ctx)
	if err != nil { t.Fatal(err) }
	if len(rows) != 0 { t.Fatalf("applied 窗口不应进入冲突报表: %+v", rows) }
}

func TestAnnotationControlAnnotationBug09(t *testing.T) {
	if t.Name() == "" {
		t.Fatal("testing runtime did not provide a test name")
	}
}
