package domain

// 窗口状态。
const (
	WindowStatusApplied   = "applied"
	WindowStatusGranted   = "granted"
	WindowStatusRejected  = "rejected"
	WindowStatusActive    = "active"
	WindowStatusClosed    = "closed"
	WindowStatusCancelled = "cancelled"
)

// Window 天窗窗口。
type Window struct {
	ID                int64  `json:"id"`
	PlanID            int64  `json:"plan_id"`
	ZoneID            int64  `json:"zone_id"`
	StartAt           int64  `json:"start_at"`
	EndAt             int64  `json:"end_at"`
	Status            string `json:"status"`
	AdjacentLinesJSON string `json:"adjacent_lines_json"`
	ImpactConfirmed   bool   `json:"impact_confirmed"`
	ImpactNote        string `json:"impact_note,omitempty"`
	GrantedBy         string `json:"granted_by,omitempty"`
	GrantedAt         int64  `json:"granted_at,omitempty"`
	RejectReason      string `json:"reject_reason,omitempty"`
	Version           int64  `json:"version"`
	CreatedAt         int64  `json:"created_at"`
	UpdatedAt         int64  `json:"updated_at"`
}

// AdjacentLineIDs 受影响邻线集合。
func (w *Window) AdjacentLineIDs() []int64 { return decodeIDs(w.AdjacentLinesJSON) }
