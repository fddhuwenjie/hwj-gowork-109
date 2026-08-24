package domain_test

import (
	"testing"

	"hwj-gowork-109/internal/domain"
)

func TestTransitions(t *testing.T) {
	cases := []struct {
		entity, from, action, want string
		ok                         bool
	}{
		{domain.EntityPlan, domain.PlanStatusDraft, "approve", domain.PlanStatusApproved, true},
		{domain.EntityPlan, domain.PlanStatusApproved, "approve", "", false},
		{domain.EntityWindow, domain.WindowStatusApplied, "grant", domain.WindowStatusGranted, true},
		{domain.EntityWindow, domain.WindowStatusGranted, "activate", domain.WindowStatusActive, true},
		{domain.EntityWindow, domain.WindowStatusApplied, "activate", "", false},
		// active 只能按正常闭环 close；直接 cancel 会留下封锁/接地/作业组孤儿记录，故被拒绝。
		{domain.EntityWindow, domain.WindowStatusActive, "cancel", "", false},
		{domain.EntityWindow, domain.WindowStatusActive, "close", domain.WindowStatusClosed, true},
		{domain.EntityWindow, domain.WindowStatusClosed, "grant", "", false},
		{domain.EntityBlockade, domain.BlockadeStatusEffective, "lift", domain.BlockadeStatusLifted, true},
		{domain.EntityGrounding, domain.GroundingStatusConfirmed, "remove", domain.GroundingStatusRemoved, true},
		{domain.EntityDefect, domain.DefectStatusOpen, "close", "", false},
		{domain.EntityDefect, domain.DefectStatusProcessing, "close", domain.DefectStatusClosed, true},
		{domain.EntityPowerRequest, domain.PowerRequestStatusApplied, "approve", domain.PowerRequestStatusApproved, true},
		{domain.EntityPermit, domain.PermitStatusIssued, "expire", domain.PermitStatusExpired, true},
		{domain.EntityRuleVersion, domain.RuleStatusDraft, "activate", domain.RuleStatusActive, true},
	}
	for _, c := range cases {
		to, err := domain.CheckTransition(c.entity, c.from, c.action)
		if c.ok && (err != nil || to != c.want) {
			t.Errorf("%s %s --%s--> 期望 %s，实际 %s err=%v", c.entity, c.from, c.action, c.want, to, err)
		}
		if !c.ok && err == nil {
			t.Errorf("%s %s --%s--> 应被拒绝", c.entity, c.from, c.action)
		}
	}
}

func TestEscalateLevel(t *testing.T) {
	if domain.EscalateLevel(domain.DefectLevelLow) != domain.DefectLevelMedium {
		t.Error("low 应升级为 medium")
	}
	if domain.EscalateLevel(domain.DefectLevelCritical) != domain.DefectLevelCritical {
		t.Error("critical 应封顶")
	}
}

func TestRuleContentValidate(t *testing.T) {
	valid := domain.RuleContent{
		GroundingValidMinutes: 240, PermitValidMinutes: 120,
		DefectEscalateHours: 24, BlockadeMaxHours: 8, WindowMaxHours: 12, GroundingWarnMinutes: 30,
	}
	if err := valid.Validate(); err != nil {
		t.Fatalf("合法规则应通过: %v", err)
	}
	invalid := valid
	invalid.WindowMaxHours = 0
	if err := invalid.Validate(); err == nil {
		t.Fatal("非法字段应被拒绝")
	}
}
