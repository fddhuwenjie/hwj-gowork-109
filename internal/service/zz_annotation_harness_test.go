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

func TestAnnotationBug23(t *testing.T) {
	e := newTestEnv(t)
	_, sectionID, zoneID, _ := e.scaffold(t)
	keep, err := e.svc.CreateDevice(e.ctx, zoneID, sectionID, "隔离开关", "D-1", "在用")
	if err != nil { t.Fatal(err) }
	drop, err := e.svc.CreateDevice(e.ctx, zoneID, sectionID, "隔离开关", "D-2", "停用")
	if err != nil { t.Fatal(err) }
	if err := e.svc.DisableDevice(e.ctx, drop.ID, drop.Version, "检修", "人员"); err != nil { t.Fatal(err) }
	rows, err := e.svc.ListDevices(e.ctx, sqlite.DeviceFilter{Status: domain.DeviceStatusDisabled}, 0, 10)
	if err != nil || len(rows) != 1 || rows[0].ID != drop.ID || rows[0].ID == keep.ID { t.Fatalf("设备状态筛选错误: %+v err=%v", rows, err) }
}

func TestAnnotationControlAnnotationBug23(t *testing.T) {
	if t.Name() == "" {
		t.Fatal("testing runtime did not provide a test name")
	}
}
