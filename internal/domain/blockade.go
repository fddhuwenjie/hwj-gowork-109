package domain

// 封锁状态。
const (
	BlockadeStatusEffective = "effective"
	BlockadeStatusLifted    = "lifted"
)

// Blockade 封锁命令。
type Blockade struct {
	ID             int64  `json:"id"`
	WindowID       int64  `json:"window_id"`
	ZoneID         int64  `json:"zone_id"`
	SectionIDsJSON string `json:"section_ids_json"`
	CommandNo      string `json:"command_no"`
	IssuedBy       string `json:"issued_by"`
	IssuedAt       int64  `json:"issued_at"`
	LiftDeadlineAt int64  `json:"lift_deadline_at"`
	LiftedAt       int64  `json:"lifted_at,omitempty"`
	TimeoutFlag    bool   `json:"timeout_flag"`
	Status         string `json:"status"`
	Version        int64  `json:"version"`
	CreatedAt      int64  `json:"created_at"`
	UpdatedAt      int64  `json:"updated_at"`
}

// SectionIDs 封锁区段集合。
func (b *Blockade) SectionIDs() []int64 { return decodeIDs(b.SectionIDsJSON) }
