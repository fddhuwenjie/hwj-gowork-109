package domain

import "fmt"

// 状态机实体名。
const (
	EntityPlan         = "plan"
	EntityWindow       = "window"
	EntityBlockade     = "blockade"
	EntityGrounding    = "grounding"
	EntityWorkGroup    = "workgroup"
	EntityDefect       = "defect"
	EntityPowerRequest = "power_request"
	EntityPermit       = "permit"
	EntityRuleVersion  = "rule_version"
)

// transitions 状态转换表：实体 -> 当前状态 -> 动作 -> 目标状态。
var transitions = map[string]map[string]map[string]string{
	EntityPlan: {
		PlanStatusDraft: {
			"approve": PlanStatusApproved,
			"cancel":  PlanStatusCancelled,
		},
		PlanStatusApproved: {
			"complete": PlanStatusCompleted,
			"cancel":   PlanStatusCancelled,
		},
	},
	EntityWindow: {
		WindowStatusApplied: {
			"grant":  WindowStatusGranted,
			"reject": WindowStatusRejected,
			"cancel": WindowStatusCancelled,
		},
		WindowStatusGranted: {
			"activate": WindowStatusActive,
			"cancel":   WindowStatusCancelled,
		},
		WindowStatusActive: {
			"close": WindowStatusClosed,
			"cancel": WindowStatusCancelled,
		},
	},
	EntityBlockade: {
		BlockadeStatusEffective: {
			"lift": BlockadeStatusLifted,
		},
	},
	EntityGrounding: {
		GroundingStatusConfirmed: {
			"extend": GroundingStatusConfirmed,
			"remove": GroundingStatusRemoved,
		},
	},
	EntityWorkGroup: {
		WorkGroupStatusFormed: {
			"start": WorkGroupStatusWorking,
		},
		WorkGroupStatusWorking: {
			"finish": WorkGroupStatusFinished,
		},
	},
	EntityDefect: {
		DefectStatusOpen: {
			"start": DefectStatusProcessing,
		},
		DefectStatusProcessing: {
			"close": DefectStatusClosed,
		},
	},
	EntityPowerRequest: {
		PowerRequestStatusApplied: {
			"approve": PowerRequestStatusApproved,
			"reject":  PowerRequestStatusRejected,
		},
	},
	EntityPermit: {
		PermitStatusIssued: {
			"expire": PermitStatusExpired,
			"revoke": PermitStatusRevoked,
		},
	},
	EntityRuleVersion: {
		RuleStatusDraft: {
			"activate": RuleStatusActive,
		},
		RuleStatusActive: {
			"retire": RuleStatusRetired,
		},
	},
}

// CheckTransition 校验实体从 from 状态执行 action 是否合法，返回目标状态。
func CheckTransition(entity, from, action string) (string, error) {
	byFrom, ok := transitions[entity]
	if !ok {
		return "", fmt.Errorf("未知状态机实体: %s", entity)
	}
	byAction, ok := byFrom[from]
	if !ok {
		return "", fmt.Errorf("实体 %s 不存在状态 %s", entity, from)
	}
	to, ok := byAction[action]
	if !ok {
		return "", fmt.Errorf("实体 %s 不允许从状态 %s 执行动作 %s", entity, from, action)
	}
	return to, nil
}

// CanTransition 判断转换是否合法。
func CanTransition(entity, from, action string) bool {
	_, err := CheckTransition(entity, from, action)
	return err == nil
}
