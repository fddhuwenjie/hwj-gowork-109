package service

import (
	"context"
	"strings"

	"hwj-gowork-109/internal/audit"
	"hwj-gowork-109/internal/domain"
	"hwj-gowork-109/internal/httpx"
	"hwj-gowork-109/internal/sqlite"
)

// CreateLine 线路建档。
func (s *Service) CreateLine(ctx context.Context, code, name string) (*domain.Line, error) {
	if strings.TrimSpace(code) == "" || strings.TrimSpace(name) == "" {
		return nil, httpx.Validation("线路编码与名称不能为空")
	}
	line, err := s.db.Repos().CreateLine(ctx, code, name, s.now())
	if err != nil {
		return nil, mapErr(err)
	}
	return line, nil
}

// GetLine 查询线路。
func (s *Service) GetLine(ctx context.Context, id int64) (*domain.Line, error) {
	line, err := s.db.Repos().GetLine(ctx, id)
	if err != nil {
		return nil, mapErr(err)
	}
	return line, nil
}

// ListLines 分页查询线路。
func (s *Service) ListLines(ctx context.Context, f sqlite.LineFilter, cursor int64, limit int) ([]domain.Line, error) {
	items, err := s.db.Repos().ListLines(ctx, f, cursor, limit)
	if err != nil {
		return nil, mapErr(err)
	}
	return items, nil
}

// AddAdjacency 添加邻线关系，双向写入。
// 邻线关系是无向的：从 A 发起添加到 B 时，必须同时写入 A->B 与 B->A 两条，
// 否则从邻线 B 反向查询时为空，邻线影响校核会漏掉受影响线路。
// 任一方向已存在（唯一约束冲突）视为幂等成功；两条均已存在则不重复写审计。
func (s *Service) AddAdjacency(ctx context.Context, lineID, adjacentLineID int64, actor string) error {
	if lineID == adjacentLineID {
		return httpx.Validation("线路不能与自身相邻")
	}
	if _, err := s.db.Repos().GetLine(ctx, lineID); err != nil {
		return mapErr(err)
	}
	if _, err := s.db.Repos().GetLine(ctx, adjacentLineID); err != nil {
		return mapErr(err)
	}
	return mapErr(s.db.WithinTx(ctx, func(tx *sqlite.Repos) error {
		newForward, newReverse := false, false
		if err := tx.AddAdjacency(ctx, lineID, adjacentLineID, s.now()); err != nil {
			if err != sqlite.ErrDuplicate {
				return err
			}
		} else {
			newForward = true
		}
		// 反向写入与正向写入在同一事务内，保证两者同存同亡。
		if err := tx.AddAdjacency(ctx, adjacentLineID, lineID, s.now()); err != nil {
			if err != sqlite.ErrDuplicate {
				return err
			}
		} else {
			newReverse = true
		}
		// 两条均已存在为幂等重放，跳过审计；任一新写入则补齐反向并记一次审计。
		if !newForward && !newReverse {
			return nil
		}
		return audit.Record(ctx, tx, "line_adjacency", lineID, "add", actor, nil,
			map[string]any{"line_id": lineID, "adjacent_line_id": adjacentLineID}, s.now())
	}))
}

// AdjacentLineIDs 查询邻线集合。
func (s *Service) AdjacentLineIDs(ctx context.Context, lineID int64) ([]int64, error) {
	ids, err := s.db.Repos().AdjacentLineIDs(ctx, lineID)
	if err != nil {
		return nil, mapErr(err)
	}
	return ids, nil
}

// CreateSection 创建线路区间。
func (s *Service) CreateSection(ctx context.Context, lineID int64, code, name string, startKM, endKM float64) (*domain.Section, error) {
	if strings.TrimSpace(code) == "" || strings.TrimSpace(name) == "" {
		return nil, httpx.Validation("区间编码与名称不能为空")
	}
	if endKM <= startKM {
		return nil, httpx.Validation("区间终止里程必须大于起始里程")
	}
	if _, err := s.db.Repos().GetLine(ctx, lineID); err != nil {
		return nil, mapErr(err)
	}
	sec := &domain.Section{
		LineID: lineID, Code: code, Name: name,
		StartKM: startKM, EndKM: endKM,
		Status: domain.SectionStatusEnabled, CreatedAt: s.now(),
	}
	out, err := s.db.Repos().CreateSection(ctx, sec)
	if err != nil {
		return nil, mapErr(err)
	}
	return out, nil
}

// GetSection 查询区间。
func (s *Service) GetSection(ctx context.Context, id int64) (*domain.Section, error) {
	sec, err := s.db.Repos().GetSection(ctx, id)
	if err != nil {
		return nil, mapErr(err)
	}
	return sec, nil
}

// ListSections 分页查询区间。
func (s *Service) ListSections(ctx context.Context, f sqlite.SectionFilter, cursor int64, limit int) ([]domain.Section, error) {
	items, err := s.db.Repos().ListSections(ctx, f, cursor, limit)
	if err != nil {
		return nil, mapErr(err)
	}
	return items, nil
}

// CreateZone 创建供电分区。
func (s *Service) CreateZone(ctx context.Context, lineID int64, code, name string) (*domain.PowerZone, error) {
	if strings.TrimSpace(code) == "" || strings.TrimSpace(name) == "" {
		return nil, httpx.Validation("分区编码与名称不能为空")
	}
	if _, err := s.db.Repos().GetLine(ctx, lineID); err != nil {
		return nil, mapErr(err)
	}
	zone := &domain.PowerZone{LineID: lineID, Code: code, Name: name,
		Status: domain.ZoneStatusEnabled, CreatedAt: s.now()}
	out, err := s.db.Repos().CreateZone(ctx, zone)
	if err != nil {
		return nil, mapErr(err)
	}
	return out, nil
}

// GetZone 查询分区。
func (s *Service) GetZone(ctx context.Context, id int64) (*domain.PowerZone, error) {
	zone, err := s.db.Repos().GetZone(ctx, id)
	if err != nil {
		return nil, mapErr(err)
	}
	return zone, nil
}

// ListZones 分页查询分区。
func (s *Service) ListZones(ctx context.Context, f sqlite.ZoneFilter, cursor int64, limit int) ([]domain.PowerZone, error) {
	items, err := s.db.Repos().ListZones(ctx, f, cursor, limit)
	if err != nil {
		return nil, mapErr(err)
	}
	return items, nil
}

// BindZoneSection 绑定分区-区段，校验两者属于同一线路。
func (s *Service) BindZoneSection(ctx context.Context, zoneID, sectionID int64, actor string) error {
	zone, err := s.db.Repos().GetZone(ctx, zoneID)
	if err != nil {
		return mapErr(err)
	}
	sec, err := s.db.Repos().GetSection(ctx, sectionID)
	if err != nil {
		return mapErr(err)
	}
	if zone.LineID != sec.LineID {
		return httpx.RuleViolation("分区与区段不属于同一线路")
	}
	err = s.db.Repos().BindZoneSection(ctx, zoneID, sectionID, s.now())
	if err == sqlite.ErrDuplicate {
		return httpx.StateConflict("该区段已绑定到此分区")
	}
	return mapErr(err)
}

// ZoneSectionIDs 查询分区覆盖的区段集合。
func (s *Service) ZoneSectionIDs(ctx context.Context, zoneID int64) ([]int64, error) {
	ids, err := s.db.Repos().ZoneSectionIDs(ctx, zoneID)
	if err != nil {
		return nil, mapErr(err)
	}
	return ids, nil
}

// CreateDevice 登记接触网设备。
func (s *Service) CreateDevice(ctx context.Context, zoneID, sectionID int64, kind, code, name string) (*domain.Device, error) {
	if strings.TrimSpace(code) == "" || strings.TrimSpace(name) == "" || strings.TrimSpace(kind) == "" {
		return nil, httpx.Validation("设备类型、编码与名称不能为空")
	}
	zone, err := s.db.Repos().GetZone(ctx, zoneID)
	if err != nil {
		return nil, mapErr(err)
	}
	sec, err := s.db.Repos().GetSection(ctx, sectionID)
	if err != nil {
		return nil, mapErr(err)
	}
	if zone.LineID != sec.LineID {
		return nil, httpx.RuleViolation("设备分区与区段不属于同一线路")
	}
	dev := &domain.Device{
		ZoneID: zoneID, SectionID: sectionID, Kind: kind, Code: code, Name: name,
		Status: domain.DeviceStatusInService, CreatedAt: s.now(),
	}
	out, err := s.db.Repos().CreateDevice(ctx, dev)
	if err != nil {
		return nil, mapErr(err)
	}
	return out, nil
}

// GetDevice 查询设备。
func (s *Service) GetDevice(ctx context.Context, id int64) (*domain.Device, error) {
	dev, err := s.db.Repos().GetDevice(ctx, id)
	if err != nil {
		return nil, mapErr(err)
	}
	return dev, nil
}

// ListDevices 分页查询设备。
func (s *Service) ListDevices(ctx context.Context, f sqlite.DeviceFilter, cursor int64, limit int) ([]domain.Device, error) {
	items, err := s.db.Repos().ListDevices(ctx, f, cursor, limit)
	if err != nil {
		return nil, mapErr(err)
	}
	return items, nil
}

// DisableDevice 停用设备（逻辑删除 + 乐观锁 + 审计）。
func (s *Service) DisableDevice(ctx context.Context, id, version int64, reason, actor string) error {
	if strings.TrimSpace(reason) == "" {
		return httpx.Validation("停用原因不能为空")
	}
	return mapErr(s.db.WithinTx(ctx, func(tx *sqlite.Repos) error {
		dev, err := tx.GetDevice(ctx, id)
		if err != nil {
			return err
		}
		if dev.Version != version {
			return sqlite.ErrVersionConflict
		}
		if dev.Status == domain.DeviceStatusDisabled {
			return httpx.StateConflict("设备已处于停用状态")
		}
		if err := tx.DisableDevice(ctx, id, version, reason, s.now()); err != nil {
			return err
		}
		after := *dev
		after.Status = domain.DeviceStatusDisabled
		after.DisabledReason = reason
		return audit.Record(ctx, tx, "device", id, "disable", actor, dev, after, s.now())
	}))
}
