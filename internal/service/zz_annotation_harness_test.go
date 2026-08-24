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

func TestAnnotationBug02(t *testing.T) {
	e := newTestEnv(t)
	lineID, sectionID, zoneID, _ := e.scaffold(t)
	wanted, err := e.svc.CreateDevice(e.ctx, zoneID, sectionID, "隔离开关", "QS-F1", "目标设备")
	if err != nil { t.Fatal(err) }
	sec2, err := e.svc.CreateSection(e.ctx, lineID, "S-F2", "乙站-丙站", 2.4, 5.0)
	if err != nil { t.Fatal(err) }
	zone2, err := e.svc.CreateZone(e.ctx, lineID, "Z-F2", "二区")
	if err != nil { t.Fatal(err) }
	if err := e.svc.BindZoneSection(e.ctx, zone2.ID, sec2.ID, "tester"); err != nil { t.Fatal(err) }
	foreign, err := e.svc.CreateDevice(e.ctx, zone2.ID, sec2.ID, "隔离开关", "QS-F2", "其他分区设备")
	if err != nil { t.Fatal(err) }
	if err := e.svc.DisableDevice(e.ctx, foreign.ID, foreign.Version, "检修停用", "tester"); err != nil { t.Fatal(err) }
	rows, err := e.svc.ListDevices(e.ctx, sqlite.DeviceFilter{ZoneID: zoneID, Status: domain.DeviceStatusInService}, 0, 20)
	if err != nil { t.Fatal(err) }
	if len(rows) != 1 || rows[0].ID != wanted.ID { t.Fatalf("组合筛选串入其他分区设备: %+v", rows) }
}

func TestAnnotationControlAnnotationBug02(t *testing.T) {
	if t.Name() == "" {
		t.Fatal("testing runtime did not provide a test name")
	}
}
