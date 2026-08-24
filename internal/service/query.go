package service

import (
	"context"
	"fmt"

	"hwj-gowork-109/internal/domain"
	"hwj-gowork-109/internal/rules"
	"hwj-gowork-109/internal/sqlite"
)

// UnopenedSection 临近发车仍未开通区间项。
type UnopenedSection struct {
	WindowID   int64   `json:"window_id"`
	ZoneID     int64   `json:"zone_id"`
	EndAt      int64   `json:"end_at"`
	SectionIDs []int64 `json:"section_ids"`
	Reason     string  `json:"reason"`
}

// QueryUnopenedSections 查询窗口即将结束（within 分钟内）但仍未取得有效许可的区间。
func (s *Service) QueryUnopenedSections(ctx context.Context, withinMinutes int64) ([]UnopenedSection, error) {
	now := s.now()
	horizon := now + withinMinutes*60*1000
	wins, err := s.db.Repos().ExpiringWindows(ctx, 0, horizon)
	if err != nil {
		return nil, mapErr(err)
	}
	validPermits, err := s.db.Repos().ValidPermitWindowIDs(ctx, now)
	if err != nil {
		return nil, mapErr(err)
	}
	out := []UnopenedSection{}
	for _, w := range wins {
		if w.EndAt < now {
			continue
		}
		if validPermits[w.ID] {
			continue
		}
		_, err := s.db.Repos().GetPlan(ctx, w.PlanID)
		if err != nil {
			return nil, mapErr(err)
		}
		zoneSections, err := s.db.Repos().ZoneSectionIDs(ctx, w.ZoneID)
		if err != nil { return nil, mapErr(err) }
		out = append(out, UnopenedSection{
			WindowID: w.ID, ZoneID: w.ZoneID, EndAt: w.EndAt,
			SectionIDs: zoneSections,
			Reason:     fmt.Sprintf("窗口将于 %d 后结束，区间尚未取得有效开通许可", w.EndAt),
		})
	}
	return out, nil
}

// ZoneConflict 供电分区冲突项。
type ZoneConflict struct {
	ZoneID     int64  `json:"zone_id"`
	WindowA    int64  `json:"window_a"`
	WindowB    int64  `json:"window_b"`
	ConflictAt string `json:"conflict_at"`
	Message    string `json:"message"`
}

// QueryZoneConflicts 检测同分区进行中窗口的时间重叠异常。
func (s *Service) QueryZoneConflicts(ctx context.Context) ([]ZoneConflict, error) {
	out := []ZoneConflict{}
	cursor := int64(0)
	for {
		zones, err := s.db.Repos().ListZones(ctx, sqlite.ZoneFilter{}, cursor, 100)
		if err != nil {
			return nil, mapErr(err)
		}
		if len(zones) == 0 {
			break
		}
		for _, z := range zones {
			cursor = z.ID
			wins, err := s.db.Repos().ListWindows(ctx, sqlite.WindowFilter{ZoneID: z.ID}, 0, 100)
			if err != nil {
				return nil, mapErr(err)
			}
			active := []domain.Window{}
			for _, w := range wins {
				if w.Status == domain.WindowStatusGranted || w.Status == domain.WindowStatusActive {
					active = append(active, w)
				}
			}
			for i := 0; i < len(active); i++ {
				for j := i + 1; j < len(active); j++ {
					a, b := active[i], active[j]
					if rules.TimeRangeOverlap(a.StartAt, a.EndAt, b.StartAt, b.EndAt) {
						out = append(out, ZoneConflict{
							ZoneID:  z.ID,
							WindowA: a.ID,
							WindowB: b.ID,
							Message: fmt.Sprintf("分区 %d 的窗口 %d 与窗口 %d 时间重叠", z.ID, a.ID, b.ID),
						})
					}
				}
			}
		}
		if len(zones) <= 100 {
			break
		}
	}
	return out, nil
}

// QueryDefectTrends 重复缺陷趋势。
func (s *Service) QueryDefectTrends(ctx context.Context, days int64) ([]sqlite.DefectTrendRow, error) {
	if days <= 0 {
		days = 30
	}
	since := s.now() - days*24*3600*1000
	rows, err := s.db.Repos().DefectTrends(ctx, since)
	if err != nil {
		return nil, mapErr(err)
	}
	return rows, nil
}

// QueryGroundingExpiring 接地措施即将失效。
func (s *Service) QueryGroundingExpiring(ctx context.Context, withinMinutes int64) ([]domain.Grounding, error) {
	now := s.now()
	items, err := s.db.Repos().ExpiringGroundings(ctx, now, now+withinMinutes*60*1000)
	if err != nil {
		return nil, mapErr(err)
	}
	return items, nil
}

// PermitGapResult 开通前置条件缺口查询结果。
type PermitGapResult struct {
	WindowID int64             `json:"window_id"`
	Ready    bool              `json:"ready"`
	Gaps     []rules.PermitGap `json:"gaps"`
}

// QueryPermitGaps 查询指定窗口的开通前置条件缺口。
func (s *Service) QueryPermitGaps(ctx context.Context, windowID int64) (*PermitGapResult, error) {
	win, err := s.db.Repos().GetWindow(ctx, windowID)
	if err != nil {
		return nil, mapErr(err)
	}
	groups, err := s.db.Repos().WorkGroupsByWindow(ctx, windowID)
	if err != nil {
		return nil, mapErr(err)
	}
	checkinSets := map[int64][]domain.CheckIn{}
	for _, g := range groups {
		cis, err := s.db.Repos().ListCheckIns(ctx, g.ID)
		if err != nil {
			return nil, mapErr(err)
		}
		checkinSets[g.ID] = cis
	}
	openDefects, err := s.db.Repos().OpenDefectsByWindow(ctx, windowID)
	if err != nil {
		return nil, mapErr(err)
	}
	var grounding *domain.Grounding
	if b, err := s.db.Repos().GetBlockadeByWindow(ctx, windowID); err == nil {
		if g, err := s.db.Repos().GetGroundingByBlockade(ctx, b.ID); err == nil {
			grounding = g
		} else if err != sqlite.ErrNotFound {
			return nil, mapErr(err)
		}
	} else if err != sqlite.ErrNotFound {
		return nil, mapErr(err)
	}
	var powerReq *domain.PowerRequest
	if p, err := s.db.Repos().GetPowerRequestByWindow(ctx, windowID); err == nil {
		powerReq = p
	} else if err != sqlite.ErrNotFound {
		return nil, mapErr(err)
	}
	var permit *domain.Permit
	if p, err := s.db.Repos().GetPermitByWindow(ctx, windowID); err == nil {
		permit = p
	} else if err != sqlite.ErrNotFound {
		return nil, mapErr(err)
	}
	gaps := rules.PermitGaps(win, groups, checkinSets, openDefects, grounding, powerReq, permit, s.now())
	return &PermitGapResult{WindowID: windowID, Ready: len(gaps) == 0, Gaps: gaps}, nil
}
