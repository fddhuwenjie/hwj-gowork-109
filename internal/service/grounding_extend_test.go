package service_test

import (
	"strconv"
	"strings"
	"testing"

	"hwj-gowork-109/internal/sqlite"
)

// TestExtendGroundingOptimisticLock 并发续期必须保留乐观锁条件。
//
// 两个调度员先后为同一条已确认接地续期：调度员甲先续期成功（版本 v1→v2），
// 调度员乙随后基于读到的旧版本 v1 提交续期，申请一个更晚的有效期（满足"晚于当前有效期"）。
//
// 修复前：service 层的版本检查仅在 status==removed 时生效，对 confirmed 放行；
//        且 repo 层 UPDATE 的 WHERE 子句未带 version，故乙的请求会成功并把甲的有效期覆盖，
//        同时以过期视角写入审计，抹掉现场审计上下文。
// 修复后：携带旧版本的续期必须返回乐观锁冲突，前一个有效期与审计链路保持不变。
func TestExtendGroundingOptimisticLock(t *testing.T) {
	e := newTestEnv(t)
	_, sectionID, zoneID, planID := e.scaffold(t)
	_, _, g := e.activeWindow(t, planID, zoneID, sectionID)

	original := g.ValidUntil

	// 调度员甲：携带当前版本 v1 续期到 original + 1h，成功，版本推进到 2。
	masterExpiry := original + 3600_000
	if err := e.svc.ExtendGrounding(e.ctx, g.ID, g.Version, masterExpiry, "调度员甲"); err != nil {
		t.Fatalf("调度员甲续期失败: %v", err)
	}
	g, _ = e.svc.GetGrounding(e.ctx, g.ID)
	if g.Version != 2 || g.ValidUntil != masterExpiry {
		t.Fatalf("调度员甲续期后应为 version=2、valid_until 已延长，实际 version=%d valid_until=%d",
			g.Version, g.ValidUntil)
	}

	// 调度员乙：仍携带旧版本 v1，申请一个更晚的有效期（晚于当前，符合续期校验）。
	// 该请求基于陈旧的 v1 视角，绝不得覆盖甲刚写入的有效期。
	staleExpiry := masterExpiry + 3600_000
	err := e.svc.ExtendGrounding(e.ctx, g.ID, 1, staleExpiry, "调度员乙")
	requireAPIError(t, err, "version_conflict")

	// 第一个续期的有效期与版本未被并发请求抹掉。
	g, _ = e.svc.GetGrounding(e.ctx, g.ID)
	if g.Version != 2 || g.ValidUntil != masterExpiry {
		t.Fatalf("并发续期不得覆盖前一个有效期：期望 version=2 valid_until=%d，实际 version=%d valid_until=%d",
			masterExpiry, g.Version, g.ValidUntil)
	}

	// 现场审计上下文：仅存在调度员甲的一条续期审计，before 快照为续期前真实状态（valid_until=original）。
	audits, err := e.db.Repos().ListAudits(e.ctx, sqlite.AuditFilter{
		Entity: "grounding", EntityID: g.ID,
	}, 0, 10)
	if err != nil {
		t.Fatalf("查询审计失败: %v", err)
	}
	var extends int
	for _, a := range audits {
		if a.Action != "extend" {
			continue
		}
		extends++
		if a.Actor != "调度员甲" {
			t.Fatalf("续期审计应为调度员甲，实际 %s", a.Actor)
		}
		if a.BeforeJSON == "" || !strings.Contains(a.BeforeJSON, strconv.FormatInt(original, 10)) {
			t.Fatalf("续期审计 before 快照应反映续期前真实有效期 %d，实际 %q", original, a.BeforeJSON)
		}
	}
	if extends != 1 {
		t.Fatalf("携带旧版本的并发续期不得写入审计，应仅存在一条续期审计，实际 %d 条", extends)
	}
}
