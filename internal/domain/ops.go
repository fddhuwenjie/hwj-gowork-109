package domain

// Audit 审计记录。
type Audit struct {
	ID         int64  `json:"id"`
	Entity     string `json:"entity"`
	EntityID   int64  `json:"entity_id"`
	Action     string `json:"action"`
	Actor      string `json:"actor"`
	BeforeJSON string `json:"before_json,omitempty"`
	AfterJSON  string `json:"after_json,omitempty"`
	CreatedAt  int64  `json:"created_at"`
}

// 作业状态。
const (
	JobStatusPending = "pending"
	JobStatusRunning = "running"
	JobStatusDone    = "done"
	JobStatusFailed  = "failed"
)

// 作业类型。
const (
	JobTypeWindowExpiring   = "window_expiring"
	JobTypeBlockadeTimeout  = "blockade_timeout"
	JobTypeDefectEscalation = "defect_escalation"
	JobTypePermitExpiry     = "permit_expiry"
	JobTypeRetryProbe       = "retry_probe"
)

// Job 后台作业。
type Job struct {
	ID          int64  `json:"id"`
	Type        string `json:"type"`
	PayloadJSON string `json:"payload_json"`
	RunAt       int64  `json:"run_at"`
	Status      string `json:"status"`
	Attempts    int    `json:"attempts"`
	MaxAttempts int    `json:"max_attempts"`
	LastError   string `json:"last_error,omitempty"`
	CreatedAt   int64  `json:"created_at"`
	UpdatedAt   int64  `json:"updated_at"`
}

// Notification 作业告警。
type Notification struct {
	ID        int64  `json:"id"`
	JobType   string `json:"job_type"`
	RefEntity string `json:"ref_entity"`
	RefID     int64  `json:"ref_id"`
	Message   string `json:"message"`
	CreatedAt int64  `json:"created_at"`
}

// IdempotencyRecord 幂等键记录。
type IdempotencyRecord struct {
	Key          string `json:"key"`
	Method       string `json:"method"`
	Path         string `json:"path"`
	RequestHash  string `json:"request_hash"`
	StatusCode   int    `json:"status_code"`
	ResponseJSON string `json:"response_json"`
	CreatedAt    int64  `json:"created_at"`
}
