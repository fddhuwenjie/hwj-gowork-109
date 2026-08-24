package domain

// 送电申请状态。
const (
	PowerRequestStatusApplied  = "applied"
	PowerRequestStatusApproved = "approved"
	PowerRequestStatusRejected = "rejected"
)

// PowerRequest 送电申请。
type PowerRequest struct {
	ID           int64  `json:"id"`
	WindowID     int64  `json:"window_id"`
	AppliedBy    string `json:"applied_by"`
	AppliedAt    int64  `json:"applied_at"`
	Status       string `json:"status"`
	Reviewer     string `json:"reviewer,omitempty"`
	ReviewedAt   int64  `json:"reviewed_at,omitempty"`
	RejectReason string `json:"reject_reason,omitempty"`
	Version      int64  `json:"version"`
	CreatedAt    int64  `json:"created_at"`
	UpdatedAt    int64  `json:"updated_at"`
}

// 许可状态。
const (
	PermitStatusIssued  = "issued"
	PermitStatusExpired = "expired"
	PermitStatusRevoked = "revoked"
)

// Permit 开通许可。
type Permit struct {
	ID             int64  `json:"id"`
	PowerRequestID int64  `json:"power_request_id"`
	WindowID       int64  `json:"window_id"`
	SectionIDsJSON string `json:"section_ids_json"`
	IssuedBy       string `json:"issued_by"`
	IssuedAt       int64  `json:"issued_at"`
	ExpiresAt      int64  `json:"expires_at"`
	RevokeReason   string `json:"revoke_reason,omitempty"`
	Status         string `json:"status"`
	Version        int64  `json:"version"`
	CreatedAt      int64  `json:"created_at"`
	UpdatedAt      int64  `json:"updated_at"`
}

// SectionIDs 许可覆盖的区段集合。
func (p *Permit) SectionIDs() []int64 { return decodeIDs(p.SectionIDsJSON) }
