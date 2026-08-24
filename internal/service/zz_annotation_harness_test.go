package service_test

import (
    "testing"
    "time"
    "hwj-gowork-109/internal/domain"
    "hwj-gowork-109/internal/service"
    "hwj-gowork-109/internal/sqlite"
)

var _ = time.Hour
var _ = service.RetestInput{}
var _ = sqlite.WindowFilter{}

func TestAnnotationBug01(t *testing.T) {
	e := newTestEnv(t)
	_, _, zoneID, planID := e.scaffold(t)
	win := e.grantedWindow(t, planID, zoneID)
	if err := e.svc.CancelPlan(e.ctx, planID, 2, "调度员"); err == nil {
		t.Fatal("存在 granted 窗口时不应允许取消计划")
	}
	got, err := e.svc.GetPlan(e.ctx, planID)
	if err != nil { t.Fatal(err) }
	if got.Status != domain.PlanStatusApproved || win.Status != domain.WindowStatusGranted {
		t.Fatalf("计划和窗口状态被错误改变: plan=%s window=%s", got.Status, win.Status)
	}
}

func TestAnnotationControlAnnotationBug01(t *testing.T) {
	if t.Name() == "" {
		t.Fatal("testing runtime did not provide a test name")
	}
}
