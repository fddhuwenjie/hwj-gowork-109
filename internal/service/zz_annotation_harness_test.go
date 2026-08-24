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

func TestAnnotationBug28(t *testing.T) {
	e := newTestEnv(t)
	_, sectionID, zoneID, planID := e.scaffold(t)
	created, _, _ := e.activeWindow(t, planID, zoneID, sectionID)
	win, err := e.svc.GetWindow(e.ctx, created.ID)
	if err != nil {
		t.Fatalf("读取 active 窗口失败: %v", err)
	}
	if win.Status != domain.WindowStatusActive {
		t.Fatalf("前置状态错误: got %s, want %s", win.Status, domain.WindowStatusActive)
	}
	if err := e.svc.CancelWindow(e.ctx, win.ID, win.Version, "调度"); err == nil {
		t.Fatal("active 窗口不应允许取消")
	}
	got, err := e.svc.GetWindow(e.ctx, win.ID)
	if err != nil {
		t.Fatalf("重读窗口失败: %v", err)
	}
	if got.Status != domain.WindowStatusActive {
		t.Fatalf("取消失败后状态被改写: got %s, want %s", got.Status, domain.WindowStatusActive)
	}
}

func TestAnnotationControlAnnotationBug28(t *testing.T) {
	if t.Name() == "" {
		t.Fatal("testing runtime did not provide a test name")
	}
}
