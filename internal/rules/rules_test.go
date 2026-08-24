package rules_test

import (
	"testing"

	"hwj-gowork-109/internal/domain"
	"hwj-gowork-109/internal/rules"
)

func TestMissingIDs(t *testing.T) {
	if got := rules.MissingIDs([]int64{1, 2, 3}, []int64{1, 2, 3, 4}); len(got) != 0 {
		t.Fatalf("完整覆盖不应有缺失: %v", got)
	}
	got := rules.MissingIDs([]int64{1, 2, 3}, []int64{1})
	if len(got) != 2 || got[0] != 2 || got[1] != 3 {
		t.Fatalf("缺失集合应为 [2 3]，实际 %v", got)
	}
}

func TestCheckWindowDuration(t *testing.T) {
	if err := rules.CheckWindowDuration(100, 100, 12); err == nil {
		t.Fatal("结束等于开始应失败")
	}
	if err := rules.CheckWindowDuration(0, 13*3600*1000, 12); err == nil {
		t.Fatal("超过上限应失败")
	}
	if err := rules.CheckWindowDuration(0, 12*3600*1000, 12); err != nil {
		t.Fatalf("等于上限应允许: %v", err)
	}
}

func TestCheckSamePerson(t *testing.T) {
	if err := rules.CheckSamePerson("复核人", "张三", "验电人", "张三"); err == nil {
		t.Fatal("同一人应失败")
	}
	if err := rules.CheckSamePerson("复核人", "李四", "验电人", "张三"); err != nil {
		t.Fatalf("不同人应允许: %v", err)
	}
	if err := rules.CheckSamePerson("复核人", "", "验电人", "张三"); err == nil {
		t.Fatal("空姓名应失败")
	}
}

func TestAllSigned(t *testing.T) {
	checkins := []domain.CheckIn{{Member: "甲"}, {Member: "乙"}}
	if missing := rules.AllSigned([]string{"甲", "乙"}, checkins); len(missing) != 0 {
		t.Fatalf("全员签到不应有缺失: %v", missing)
	}
	if missing := rules.AllSigned([]string{"甲", "乙", "丙"}, checkins); len(missing) != 1 || missing[0] != "丙" {
		t.Fatalf("缺失应为 [丙]，实际 %v", missing)
	}
}

func TestRetestLate(t *testing.T) {
	if rules.RetestLate(false, false) {
		t.Fatal("正常复测不应为迟到")
	}
	if !rules.RetestLate(true, false) || !rules.RetestLate(false, true) {
		t.Fatal("缺陷关闭或许可签发后的复测应为迟到")
	}
}

func TestTimeRangeOverlap(t *testing.T) {
	if !rules.TimeRangeOverlap(0, 10, 5, 15) {
		t.Fatal("区间重叠应被识别")
	}
	if rules.TimeRangeOverlap(0, 10, 10, 20) {
		t.Fatal("端点相接不算重叠")
	}
}

func TestPermitGaps(t *testing.T) {
	win := &domain.Window{Status: domain.WindowStatusActive}
	g := domain.WorkGroup{ID: 1, Name: "组1", Status: domain.WorkGroupStatusWorking, MembersJSON: `["甲"]`}
	gaps := rules.PermitGaps(win, []domain.WorkGroup{g},
		map[int64][]domain.CheckIn{1: {}}, nil, nil, nil, nil, 0)
	codes := map[string]bool{}
	for _, gap := range gaps {
		codes[gap.Code] = true
	}
	for _, want := range []string{"checkin_incomplete", "workgroup_not_finished", "no_grounding", "no_power_request", "no_permit"} {
		if !codes[want] {
			t.Fatalf("应存在缺口 %s，实际缺口: %v", want, gaps)
		}
	}
}
