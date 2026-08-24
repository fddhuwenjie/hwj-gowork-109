package domain

// 供电分区状态。
const (
	ZoneStatusEnabled  = "enabled"
	ZoneStatusDisabled = "disabled"
)

// PowerZone 供电分区。
type PowerZone struct {
	ID        int64  `json:"id"`
	LineID    int64  `json:"line_id"`
	Code      string `json:"code"`
	Name      string `json:"name"`
	Status    string `json:"status"`
	Version   int64  `json:"version"`
	CreatedAt int64  `json:"created_at"`
	UpdatedAt int64  `json:"updated_at"`
}

// ZoneSection 分区-区段映射。
type ZoneSection struct {
	ZoneID    int64 `json:"zone_id"`
	SectionID int64 `json:"section_id"`
	CreatedAt int64 `json:"created_at"`
}

// 设备状态。
const (
	DeviceStatusInService = "in_service"
	DeviceStatusDisabled  = "disabled"
)

// Device 接触网设备。
type Device struct {
	ID             int64  `json:"id"`
	ZoneID         int64  `json:"zone_id"`
	SectionID      int64  `json:"section_id"`
	Kind           string `json:"kind"`
	Code           string `json:"code"`
	Name           string `json:"name"`
	Status         string `json:"status"`
	DisabledReason string `json:"disabled_reason,omitempty"`
	DisabledAt     int64  `json:"disabled_at,omitempty"`
	Version        int64  `json:"version"`
	CreatedAt      int64  `json:"created_at"`
	UpdatedAt      int64  `json:"updated_at"`
}
