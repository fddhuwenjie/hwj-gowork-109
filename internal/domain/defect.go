package domain

// 缺陷等级。
const (
	DefectLevelLow      = "low"
	DefectLevelMedium   = "medium"
	DefectLevelHigh     = "high"
	DefectLevelCritical = "critical"
)

// defectRank 缺陷等级权重，用于升级。
var defectRank = map[string]int{
	DefectLevelLow:      1,
	DefectLevelMedium:   2,
	DefectLevelHigh:     3,
	DefectLevelCritical: 4,
}

// EscalateLevel 返回升级后的缺陷等级，critical 封顶。
func EscalateLevel(level string) string {
	switch level {
	case DefectLevelLow:
		return DefectLevelMedium
	case DefectLevelMedium:
		return DefectLevelHigh
	default:
		return DefectLevelCritical
	}
}

// ValidDefectLevel 校验缺陷等级合法。
func ValidDefectLevel(level string) bool {
	_, ok := defectRank[level]
	return ok
}

// 缺陷状态。
const (
	DefectStatusOpen       = "open"
	DefectStatusProcessing = "processing"
	DefectStatusClosed     = "closed"
)

// Defect 缺陷记录。
type Defect struct {
	ID          int64  `json:"id"`
	WindowID    int64  `json:"window_id"`
	DeviceID    int64  `json:"device_id,omitempty"`
	SectionID   int64  `json:"section_id"`
	Title       string `json:"title"`
	Level       string `json:"level"`
	Description string `json:"description"`
	Status      string `json:"status"`
	FoundBy     string `json:"found_by"`
	FoundAt     int64  `json:"found_at"`
	DueAt       int64  `json:"due_at"`
	Escalations int    `json:"escalations"`
	ClosedBy    string `json:"closed_by,omitempty"`
	ClosedAt    int64  `json:"closed_at,omitempty"`
	Version     int64  `json:"version"`
	CreatedAt   int64  `json:"created_at"`
	UpdatedAt   int64  `json:"updated_at"`
}

// 复测结论。
const (
	RetestResultPassed = "passed"
	RetestResultFailed = "failed"
)

// Retest 复测结果。
type Retest struct {
	ID         int64  `json:"id"`
	DefectID   int64  `json:"defect_id"`
	Result     string `json:"result"`
	Conclusion string `json:"conclusion"`
	TestedBy   string `json:"tested_by"`
	TestedAt   int64  `json:"tested_at"`
	Accepted   bool   `json:"accepted"`
	Late       bool   `json:"late"`
	CreatedAt  int64  `json:"created_at"`
}
