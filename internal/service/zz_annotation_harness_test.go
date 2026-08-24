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

func TestAnnotationBug16(t *testing.T) {
	e := newTestEnv(t)
	_, sectionID, zoneID, planID := e.scaffold(t)
	win, _, _ := e.activeWindow(t, planID, zoneID, sectionID)
	pr, err := e.svc.ApplyPowerRequest(e.ctx, win.ID, "申请人")
	if err != nil { t.Fatal(err) }
	old := &domain.Permit{PowerRequestID: pr.ID, WindowID: win.ID, SectionIDsJSON: domain.EncodeIDs([]int64{sectionID}), IssuedBy: "旧值", IssuedAt: 1, ExpiresAt: 2, CreatedAt: 1}
	newer := &domain.Permit{PowerRequestID: pr.ID, WindowID: win.ID, SectionIDsJSON: domain.EncodeIDs([]int64{sectionID}), IssuedBy: "新值", IssuedAt: 3, ExpiresAt: 4, CreatedAt: 3}
	if _, err := e.db.Repos().CreatePermit(e.ctx, old); err != nil { t.Fatal(err) }
	if _, err := e.db.Repos().CreatePermit(e.ctx, newer); err != nil { t.Fatal(err) }
	got, err := e.db.Repos().GetPermitByWindow(e.ctx, win.ID)
	if err != nil || got.ID != newer.ID { t.Fatalf("没有返回最新许可: got=%+v err=%v", got, err) }
}

func TestAnnotationControlAnnotationBug16(t *testing.T) {
	if t.Name() == "" {
		t.Fatal("testing runtime did not provide a test name")
	}
}
