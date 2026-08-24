package domain

import "encoding/json"

// 计划状态。
const (
	PlanStatusDraft     = "draft"
	PlanStatusApproved  = "approved"
	PlanStatusCancelled = "cancelled"
	PlanStatusCompleted = "completed"
)

// Plan 检修计划；批准时冻结分区集合、影响区段集合与规则快照。
type Plan struct {
	ID               int64  `json:"id"`
	LineID           int64  `json:"line_id"`
	Title            string `json:"title"`
	Description      string `json:"description"`
	RuleVersionID    int64  `json:"rule_version_id"`
	RuleSnapshotJSON string `json:"rule_snapshot_json"`
	ZoneIDsJSON      string `json:"zone_ids_json"`
	SectionIDsJSON   string `json:"section_ids_json"`
	Status           string `json:"status"`
	ApprovedAt       int64  `json:"approved_at,omitempty"`
	ApprovedBy       string `json:"approved_by,omitempty"`
	Version          int64  `json:"version"`
	CreatedAt        int64  `json:"created_at"`
	UpdatedAt        int64  `json:"updated_at"`
}

// ZoneIDs 解析冻结分区集合。
func (p *Plan) ZoneIDs() []int64 { return decodeIDs(p.ZoneIDsJSON) }

// SectionIDs 解析冻结影响区段集合。
func (p *Plan) SectionIDs() []int64 { return decodeIDs(p.SectionIDsJSON) }

// RuleSnapshot 解析冻结的规则快照。
func (p *Plan) RuleSnapshot() (RuleContent, error) {
	var rc RuleContent
	if err := json.Unmarshal([]byte(p.RuleSnapshotJSON), &rc); err != nil {
		return rc, err
	}
	return rc, nil
}

// encodeIDs 将 id 集合编码为 JSON 数组文本。
func EncodeIDs(ids []int64) string {
	if ids == nil {
		ids = []int64{}
	}
	buf, _ := json.Marshal(ids)
	return string(buf)
}

func decodeIDs(s string) []int64 {
	ids := []int64{}
	if s == "" {
		return ids
	}
	_ = json.Unmarshal([]byte(s), &ids)
	return ids
}

// ContainsID 判断 id 是否在集合内。
func ContainsID(ids []int64, id int64) bool {
	for _, v := range ids {
		if v == id {
			return true
		}
	}
	return false
}
