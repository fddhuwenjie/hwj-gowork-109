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

func TestAnnotationBug14(t *testing.T) {
	e := newTestEnv(t)
	_, sectionID, zoneID, planID := e.scaffold(t)
	win := e.grantedWindow(t, planID, zoneID)
	b, err := e.svc.IssueBlockade(e.ctx, win.ID, "BLK-14", "电调", []int64{sectionID})
	if err != nil { t.Fatal(err) }
	if _, err := e.svc.ConfirmGrounding(e.ctx, b.ID, []int64{sectionID}, []string{"K0+100"}, "验电人"); err != nil { t.Fatal(err) }
	g, err := e.svc.CreateWorkGroup(e.ctx, win.ID, "作业组", "甲", []string{"甲", "乙"})
	if err != nil { t.Fatal(err) }
	if _, _, err := e.svc.CheckIn(e.ctx, g.ID, "甲"); err != nil { t.Fatal(err) }
	if err := e.svc.FinishWorkGroup(e.ctx, g.ID, g.Version, "甲"); err == nil { t.Fatal("仍有成员未签到时不应完工") }
}

func TestAnnotationControlAnnotationBug14(t *testing.T) {
	if t.Name() == "" {
		t.Fatal("testing runtime did not provide a test name")
	}
}
