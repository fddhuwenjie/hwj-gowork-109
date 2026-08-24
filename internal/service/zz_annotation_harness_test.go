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

func TestAnnotationBug08(t *testing.T) {
	e := newTestEnv(t)
	_, sectionID, zoneID, planID := e.scaffold(t)
	win, _, _ := e.activeWindow(t, planID, zoneID, sectionID)
	pr, err := e.svc.ApplyPowerRequest(e.ctx, win.ID, "申请人")
	if err != nil { t.Fatal(err) }
	now := win.EndAt
	p := &domain.Permit{PowerRequestID: pr.ID, WindowID: win.ID, SectionIDsJSON: domain.EncodeIDs([]int64{sectionID}), IssuedBy: "调度", IssuedAt: now, ExpiresAt: now, CreatedAt: now}
	if _, err := e.db.Repos().CreatePermit(e.ctx, p); err != nil { t.Fatal(err) }
	e.clk.Advance(time.Duration(now-e.clk.Now().UnixMilli()) * time.Millisecond)
	rows, err := e.svc.QueryUnopenedSections(e.ctx, 0)
	if err != nil { t.Fatal(err) }
	if len(rows) != 0 { t.Fatalf("到期边界许可被误判为无效: %+v", rows) }
}

func TestAnnotationControlAnnotationBug08(t *testing.T) {
	if t.Name() == "" {
		t.Fatal("testing runtime did not provide a test name")
	}
}
