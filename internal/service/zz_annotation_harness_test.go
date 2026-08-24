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

func TestAnnotationBug03(t *testing.T) {
	e := newTestEnv(t)
	_, sectionID, zoneID, planID := e.scaffold(t)
	_, _, g := e.activeWindow(t, planID, zoneID, sectionID)
	first := g.ValidUntil + 3600_000
	if err := e.svc.ExtendGrounding(e.ctx, g.ID, g.Version, first, "甲"); err != nil { t.Fatal(err) }
	current, err := e.svc.GetGrounding(e.ctx, g.ID)
	if err != nil { t.Fatal(err) }
	if current.Version != 2 || current.ValidUntil != first { t.Fatalf("首次续期状态异常: %+v", current) }
	if err := e.svc.ExtendGrounding(e.ctx, g.ID, g.Version, first+3600_000, "乙"); err == nil { t.Fatal("旧版本续期请求不应成功") }
	got, _ := e.svc.GetGrounding(e.ctx, g.ID)
	if got.Version != 2 || got.ValidUntil != first { t.Fatalf("旧版本覆盖了接地有效期: %+v", got) }
}

func TestAnnotationControlAnnotationBug03(t *testing.T) {
	if t.Name() == "" {
		t.Fatal("testing runtime did not provide a test name")
	}
}
