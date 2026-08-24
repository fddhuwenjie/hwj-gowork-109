// Package domain 定义领域实体、状态枚举与状态转换表。
package domain

// 线路状态。
const (
	LineStatusEnabled  = "enabled"
	LineStatusDisabled = "disabled"
)

// Line 轨道交通线路。
type Line struct {
	ID        int64  `json:"id"`
	Code      string `json:"code"`
	Name      string `json:"name"`
	Status    string `json:"status"`
	CreatedAt int64  `json:"created_at"`
	UpdatedAt int64  `json:"updated_at"`
}

// 区间状态。
const (
	SectionStatusEnabled  = "enabled"
	SectionStatusDisabled = "disabled"
)

// Section 线路区间，是封锁、接地、开通的最小作业单元。
type Section struct {
	ID        int64   `json:"id"`
	LineID    int64   `json:"line_id"`
	Code      string  `json:"code"`
	Name      string  `json:"name"`
	StartKM   float64 `json:"start_km"`
	EndKM     float64 `json:"end_km"`
	Status    string  `json:"status"`
	Version   int64   `json:"version"`
	CreatedAt int64   `json:"created_at"`
	UpdatedAt int64   `json:"updated_at"`
}

// LineAdjacency 邻线关系。
type LineAdjacency struct {
	ID             int64 `json:"id"`
	LineID         int64 `json:"line_id"`
	AdjacentLineID int64 `json:"adjacent_line_id"`
	CreatedAt      int64 `json:"created_at"`
}
