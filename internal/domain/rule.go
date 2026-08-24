package domain

import "encoding/json"

// 规则版本状态。
const (
	RuleStatusDraft   = "draft"
	RuleStatusActive  = "active"
	RuleStatusRetired = "retired"
)

// RuleContent 检修规则内容，作为 JSON 存入 rule_versions.content_json，
// 计划批准时整体冻结为快照。
type RuleContent struct {
	// GroundingValidMinutes 接地措施有效时长（分钟）。
	GroundingValidMinutes int `json:"grounding_valid_minutes"`
	// PermitValidMinutes 开通许可有效时长（分钟）。
	PermitValidMinutes int `json:"permit_valid_minutes"`
	// DefectEscalateHours 缺陷升级时限（小时）。
	DefectEscalateHours int `json:"defect_escalate_hours"`
	// BlockadeMaxHours 封锁解除期限（小时）。
	BlockadeMaxHours int `json:"blockade_max_hours"`
	// WindowMaxHours 窗口最长时长（小时）。
	WindowMaxHours int `json:"window_max_hours"`
	// GroundingWarnMinutes 接地临期告警阈值（分钟）。
	GroundingWarnMinutes int `json:"grounding_warn_minutes"`
}

// Validate 校验规则内容完整且为正。
func (rc RuleContent) Validate() error {
	if rc.GroundingValidMinutes <= 0 {
		return errField("grounding_valid_minutes")
	}
	if rc.PermitValidMinutes <= 0 {
		return errField("permit_valid_minutes")
	}
	if rc.DefectEscalateHours <= 0 {
		return errField("defect_escalate_hours")
	}
	if rc.BlockadeMaxHours <= 0 {
		return errField("blockade_max_hours")
	}
	if rc.WindowMaxHours <= 0 {
		return errField("window_max_hours")
	}
	if rc.GroundingWarnMinutes <= 0 {
		return errField("grounding_warn_minutes")
	}
	return nil
}

type errField string

func (e errField) Error() string { return "规则字段非法: " + string(e) }

// RuleVersion 检修规则版本。
type RuleVersion struct {
	ID          int64  `json:"id"`
	LineID      int64  `json:"line_id"`
	VersionNo   string `json:"version_no"`
	ContentJSON string `json:"content_json"`
	Status      string `json:"status"`
	ActivatedAt int64  `json:"activated_at,omitempty"`
	CreatedAt   int64  `json:"created_at"`
}

// Content 解析规则内容。
func (rv *RuleVersion) Content() (RuleContent, error) {
	var rc RuleContent
	if err := json.Unmarshal([]byte(rv.ContentJSON), &rc); err != nil {
		return rc, err
	}
	return rc, nil
}
