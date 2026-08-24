package domain

import "encoding/json"

// 作业组状态。
const (
	WorkGroupStatusFormed   = "formed"
	WorkGroupStatusWorking  = "working"
	WorkGroupStatusFinished = "finished"
)

// WorkGroup 作业组。
type WorkGroup struct {
	ID          int64  `json:"id"`
	WindowID    int64  `json:"window_id"`
	Name        string `json:"name"`
	Leader      string `json:"leader"`
	MembersJSON string `json:"members_json"`
	Status      string `json:"status"`
	Version     int64  `json:"version"`
	CreatedAt   int64  `json:"created_at"`
	UpdatedAt   int64  `json:"updated_at"`
}

// Members 计划成员名单。
func (g *WorkGroup) Members() []string {
	members := []string{}
	if g.MembersJSON == "" {
		return members
	}
	_ = json.Unmarshal([]byte(g.MembersJSON), &members)
	return members
}

// CheckIn 作业签到记录。
type CheckIn struct {
	ID          int64  `json:"id"`
	WorkGroupID int64  `json:"workgroup_id"`
	Member      string `json:"member"`
	SignedAt    int64  `json:"signed_at"`
}
