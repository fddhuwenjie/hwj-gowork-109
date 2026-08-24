package domain

import "encoding/json"

// 接地状态。
const (
	GroundingStatusConfirmed = "confirmed"
	GroundingStatusRemoved   = "removed"
)

// Grounding 验电接地措施。
type Grounding struct {
	ID             int64  `json:"id"`
	BlockadeID     int64  `json:"blockade_id"`
	SectionIDsJSON string `json:"section_ids_json"`
	PointsJSON     string `json:"points_json"`
	Verifier       string `json:"verifier"`
	VerifiedAt     int64  `json:"verified_at"`
	ValidUntil     int64  `json:"valid_until"`
	RemovedBy      string `json:"removed_by,omitempty"`
	RemovedAt      int64  `json:"removed_at,omitempty"`
	Status         string `json:"status"`
	Version        int64  `json:"version"`
	CreatedAt      int64  `json:"created_at"`
	UpdatedAt      int64  `json:"updated_at"`
}

// SectionIDs 接地区段集合。
func (g *Grounding) SectionIDs() []int64 { return decodeIDs(g.SectionIDsJSON) }

// Points 接地点列表。
func (g *Grounding) Points() []string {
	points := []string{}
	if g.PointsJSON == "" {
		return points
	}
	_ = json.Unmarshal([]byte(g.PointsJSON), &points)
	return points
}

// EncodeStrings 字符串列表编码为 JSON。
func EncodeStrings(items []string) string {
	if items == nil {
		items = []string{}
	}
	buf, _ := json.Marshal(items)
	return string(buf)
}
