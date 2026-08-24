package rules

import (
	"fmt"

	"hwj-gowork-109/internal/domain"
)

// PermitGap 开通前置条件缺口项。
type PermitGap struct {
	Code    string `json:"code"`
	Message string `json:"message"`
}

// PermitGaps 汇总指定窗口距离区间开通的全部前置条件缺口。
// 调用方需准备窗口、作业组及签到、未关闭缺陷、接地、送电申请与许可的当前状态。
func PermitGaps(
	win *domain.Window,
	groups []domain.WorkGroup,
	checkinSets map[int64][]domain.CheckIn,
	openDefects []domain.Defect,
	grounding *domain.Grounding,
	powerReq *domain.PowerRequest,
	permit *domain.Permit,
	nowMs int64,
) []PermitGap {
	gaps := []PermitGap{}
	if win.Status != domain.WindowStatusActive && win.Status != domain.WindowStatusClosed {
		gaps = append(gaps, PermitGap{Code: "window_not_active", Message: "窗口未处于作业中状态"})
	}
	for _, g := range groups {
		missing := AllSigned(g.Members(), checkinSets[g.ID])
		if len(missing) > 0 {
			gaps = append(gaps, PermitGap{
				Code:    "checkin_incomplete",
				Message: fmt.Sprintf("作业组 %s 未签到成员: %v", g.Name, missing),
			})
		}
		if g.Status != domain.WorkGroupStatusFinished {
			gaps = append(gaps, PermitGap{Code: "workgroup_not_finished", Message: fmt.Sprintf("作业组 %s 未完工", g.Name)})
		}
	}
	if len(groups) == 0 {
		gaps = append(gaps, PermitGap{Code: "no_workgroup", Message: "尚未组建作业组"})
	}
	if len(openDefects) > 0 {
		gaps = append(gaps, PermitGap{
			Code:    "defect_open",
			Message: fmt.Sprintf("存在 %d 条未关闭缺陷", len(openDefects)),
		})
	}
	if grounding == nil {
		gaps = append(gaps, PermitGap{Code: "no_grounding", Message: "尚未完成验电接地确认"})
	} else if grounding.Status == domain.GroundingStatusConfirmed {
		gaps = append(gaps, PermitGap{Code: "grounding_not_removed", Message: "接地措施尚未撤除"})
	} else if grounding.ValidUntil < nowMs {
		gaps = append(gaps, PermitGap{Code: "grounding_expired", Message: "接地措施已过期"})
	}
	if powerReq == nil {
		gaps = append(gaps, PermitGap{Code: "no_power_request", Message: "尚未提交送电申请"})
	} else if powerReq.Status != domain.PowerRequestStatusApproved {
		gaps = append(gaps, PermitGap{Code: "power_not_approved", Message: "送电复核未通过"})
	}
	if permit == nil || permit.Status != domain.PermitStatusIssued {
		gaps = append(gaps, PermitGap{Code: "no_permit", Message: "尚未签发开通许可"})
	}
	return gaps
}
