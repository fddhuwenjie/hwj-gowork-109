package service_test

import (
	"testing"

	"hwj-gowork-109/internal/domain"
)

// TestCancelPlanAppliedWindowDoesNotBlock 取消计划被错误拦截的复现。
// 业务要求：只有 granted 或 active 窗口应阻止取消计划；
// 仅存在尚未批准的 applied 天窗申请时，调度员应能撤回尚未进入作业的申请。
func TestCancelPlanAppliedWindowDoesNotBlock(t *testing.T) {
	e := newTestEnv(t)
	_, _, zoneID, planID := e.scaffold(t)

	// 仅申请、尚未批准的窗口（状态 = applied）。
	start := e.clk.Now().UnixMilli() + 3600_000
	win, err := e.svc.ApplyWindow(e.ctx, planID, zoneID, start, start+7200_000)
	if err != nil {
		t.Fatalf("申请窗口失败: %v", err)
	}
	if win.Status != domain.WindowStatusApplied {
		t.Fatalf("窗口应为 applied，实际 %s", win.Status)
	}

	plan, _ := e.svc.GetPlan(e.ctx, planID)
	err = e.svc.CancelPlan(e.ctx, planID, plan.Version, "调度")
	if err != nil {
		t.Fatalf("仅存在 applied 窗口时应允许取消计划，实际被拦截: %v", err)
	}
	plan, _ = e.svc.GetPlan(e.ctx, planID)
	if plan.Status != domain.PlanStatusCancelled {
		t.Fatalf("计划应为 cancelled，实际 %s", plan.Status)
	}
}

// TestCancelPlanBlockedByGrantedWindow granted 窗口应阻止取消计划。
func TestCancelPlanBlockedByGrantedWindow(t *testing.T) {
	e := newTestEnv(t)
	_, _, zoneID, planID := e.scaffold(t)

	win := e.grantedWindow(t, planID, zoneID)
	if win.Status != domain.WindowStatusGranted {
		t.Fatalf("窗口应为 granted，实际 %s", win.Status)
	}

	plan, _ := e.svc.GetPlan(e.ctx, planID)
	err := e.svc.CancelPlan(e.ctx, planID, plan.Version, "调度")
	if err == nil {
		t.Fatal("存在 granted 窗口时应阻止取消计划")
	}
	requireAPIError(t, err, "rule_violation")
}

// TestCancelPlanBlockedByActiveWindow active 窗口应阻止取消计划。
func TestCancelPlanBlockedByActiveWindow(t *testing.T) {
	e := newTestEnv(t)
	_, sectionID, zoneID, planID := e.scaffold(t)

	win, _, _ := e.activeWindow(t, planID, zoneID, sectionID)
	win, _ = e.svc.GetWindow(e.ctx, win.ID)
	if win.Status != domain.WindowStatusActive {
		t.Fatalf("窗口应为 active，实际 %s", win.Status)
	}

	plan, _ := e.svc.GetPlan(e.ctx, planID)
	err := e.svc.CancelPlan(e.ctx, planID, plan.Version, "调度")
	if err == nil {
		t.Fatal("存在 active 窗口时应阻止取消计划")
	}
	requireAPIError(t, err, "rule_violation")
}
