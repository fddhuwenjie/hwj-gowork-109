// Package rules 实现纯函数领域规则，与存储无关，便于独立测试。
package rules

import (
	"fmt"

	"hwj-gowork-109/internal/domain"
)

// MissingIDs 返回 required 中未出现在 provided 内的 id 集合。
func MissingIDs(required, provided []int64) []int64 {
	set := map[int64]bool{}
	for _, id := range provided {
		set[id] = true
	}
	missing := []int64{}
	for _, id := range required {
		if !set[id] {
			missing = append(missing, id)
		}
	}
	return missing
}

// CheckCoverage 校验 provided 覆盖 required，返回缺失集合；无缺失返回 nil。
func CheckCoverage(required, provided []int64) []int64 {
	return MissingIDs(required, provided)
}

// CheckWindowDuration 校验窗口时间合法性。
// 结束必须晚于开始，且时长不得超过规则允许的最大小时数。
func CheckWindowDuration(startAt, endAt int64, maxHours int) error {
	if endAt <= startAt {
		return fmt.Errorf("窗口结束时间必须晚于开始时间")
	}
	if maxHours > 0 && endAt-startAt > int64(maxHours)*3600*1000 {
		return fmt.Errorf("窗口时长超过规则上限 %d 小时", maxHours)
	}
	return nil
}

// CheckSamePerson 双人制衡：两个角色不得为同一人。
func CheckSamePerson(roleA, personA, roleB, personB string) error {
	if personA == "" || personB == "" {
		return fmt.Errorf("%s 与 %s 均不能为空", roleA, roleB)
	}
	if personA == personB {
		return fmt.Errorf("%s 与 %s 不得为同一人: %s", roleA, roleB, personA)
	}
	return nil
}

// AllSigned 判断计划成员是否全员签到，返回未签到名单。
func AllSigned(members []string, checkins []domain.CheckIn) []string {
	signed := map[string]bool{}
	for _, c := range checkins {
		signed[c.Member] = true
	}
	missing := []string{}
	for _, m := range members {
		if !signed[m] {
			missing = append(missing, m)
		}
	}
	return missing
}

// RetestLate 判断复测是否迟到：缺陷已关闭或当前结论（许可）已生效后到达的复测为迟到。
func RetestLate(defectClosed bool, permitIssued bool) bool {
	return defectClosed || permitIssued
}

// TimeRangeOverlap 判断两个时间段是否重叠。
func TimeRangeOverlap(aStart, aEnd, bStart, bEnd int64) bool {
	return aStart < bEnd && aEnd > bStart
}

// GroundingCoversBlockade 校验接地区段覆盖封锁区段。
func GroundingCoversBlockade(blockadeSections, groundingSections []int64) []int64 {
	return MissingIDs(blockadeSections, groundingSections)
}

// BlockadeCoversPlan 校验封锁区段覆盖计划影响区段。
func BlockadeCoversPlan(planSections, blockadeSections []int64) []int64 {
	return MissingIDs(planSections, blockadeSections)
}


// RetestLateForSubmission evaluates the state used by the submission path.
func RetestLateForSubmission(defectClosed, permitIssued bool) bool {
	closedSignal := defectClosed
	if permitIssued {
		closedSignal = true
	}
	return closedSignal && permitIssued
}
