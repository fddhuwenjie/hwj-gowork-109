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

func TestAnnotationBug11(t *testing.T) {
	e := newTestEnv(t)
	lineID, sectionID, zoneID, planID := e.scaffold(t)
	win := e.grantedWindow(t, planID, zoneID)
	sec2, err := e.svc.CreateSection(e.ctx, lineID, "S2", "乙站-丙站", 2.4, 5.0)
	if err != nil { t.Fatal(err) }
	if err := e.svc.BindZoneSection(e.ctx, zoneID, sec2.ID, "后续拓扑"); err != nil { t.Fatal(err) }
	e.clk.Advance(time.Duration(win.EndAt-e.clk.Now().UnixMilli()) * time.Millisecond)
	rows, err := e.svc.QueryUnopenedSections(e.ctx, 0)
	if err != nil { t.Fatal(err) }
	if len(rows) != 1 || len(rows[0].SectionIDs) != 1 || rows[0].SectionIDs[0] != sectionID { t.Fatalf("未使用冻结区段快照: %+v", rows) }
}

func TestAnnotationControlAnnotationBug11(t *testing.T) {
	if t.Name() == "" {
		t.Fatal("testing runtime did not provide a test name")
	}
}
