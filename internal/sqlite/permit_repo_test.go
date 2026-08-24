package sqlite_test

import (
	"context"
	"encoding/json"
	"testing"

	"hwj-gowork-109/internal/domain"
	"hwj-gowork-109/internal/sqlite"
)

// permitFKChain 建立插入 permits 所需的最小外键链路：
// 线路 → 规则版本 → 计划 → 窗口 → 送电申请，返回窗口与送电申请 id。
// permits 仅对 window_id 建普通索引（无 UNIQUE），同一窗口可保留多条历史许可记录。
func permitFKChain(t *testing.T, db *sqlite.DB) (windowID, powerRequestID int64) {
	t.Helper()
	ctx := context.Background()
	now := int64(1_000)

	line, err := db.Repos().CreateLine(ctx, "L1", "一号线", now)
	if err != nil {
		t.Fatalf("建线失败: %v", err)
	}
	content, _ := json.Marshal(domain.RuleContent{
		GroundingValidMinutes: 240, PermitValidMinutes: 120, DefectEscalateHours: 24,
		BlockadeMaxHours: 8, WindowMaxHours: 12, GroundingWarnMinutes: 30,
	})
	rv, err := db.Repos().CreateRuleVersion(ctx, line.ID, "v1", string(content), now)
	if err != nil {
		t.Fatalf("建规则失败: %v", err)
	}
	plan, err := db.Repos().CreatePlan(ctx, &domain.Plan{
		LineID: line.ID, Title: "年检", RuleVersionID: rv.ID,
		ZoneIDsJSON: domain.EncodeIDs(nil), SectionIDsJSON: domain.EncodeIDs(nil),
		CreatedAt: now,
	})
	if err != nil {
		t.Fatalf("建计划失败: %v", err)
	}
	if err := db.Repos().ApprovePlan(ctx, plan.ID, plan.Version,
		string(content), domain.EncodeIDs(nil), domain.EncodeIDs(nil), "主任", now); err != nil {
		t.Fatalf("批准计划失败: %v", err)
	}
	zone, err := db.Repos().CreateZone(ctx, &domain.PowerZone{
		LineID: line.ID, Code: "Z1", Name: "一区",
		Status: domain.ZoneStatusEnabled, CreatedAt: now,
	})
	if err != nil {
		t.Fatalf("建分区失败: %v", err)
	}
	win, err := db.Repos().CreateWindow(ctx, &domain.Window{
		PlanID: plan.ID, ZoneID: zone.ID, StartAt: now, EndAt: now + 7200_000,
		Status: domain.WindowStatusActive, CreatedAt: now,
	})
	if err != nil {
		t.Fatalf("建窗口失败: %v", err)
	}
	pr, err := db.Repos().CreatePowerRequest(ctx, &domain.PowerRequest{
		WindowID: win.ID, AppliedBy: "李四", AppliedAt: now, CreatedAt: now,
	})
	if err != nil {
		t.Fatalf("建送电申请失败: %v", err)
	}
	return win.ID, pr.ID
}

// TestPermitByWindowReturnsLatest 复现：同一窗口保留历史许可记录后，
// 按窗口读取许可必须返回最新记录（签发人与有效期与现场一致）。
func TestPermitByWindowReturnsLatest(t *testing.T) {
	db := openTestDB(t)
	ctx := context.Background()
	windowID, powerRequestID := permitFKChain(t, db)

	// 较早的许可：签发人“旧签发人”，有效期较早。
	old, err := db.Repos().CreatePermit(ctx, &domain.Permit{
		PowerRequestID: powerRequestID, WindowID: windowID,
		SectionIDsJSON: domain.EncodeIDs([]int64{1}),
		IssuedBy: "旧签发人", IssuedAt: 2_000, ExpiresAt: 3_000, CreatedAt: 2_000,
	})
	if err != nil {
		t.Fatalf("签发旧许可失败: %v", err)
	}
	// 较新的许可：签发人“现场签发人”，有效期较晚，与现场一致。
	latest, err := db.Repos().CreatePermit(ctx, &domain.Permit{
		PowerRequestID: powerRequestID, WindowID: windowID,
		SectionIDsJSON: domain.EncodeIDs([]int64{1}),
		IssuedBy: "现场签发人", IssuedAt: 4_000, ExpiresAt: 5_000, CreatedAt: 4_000,
	})
	if err != nil {
		t.Fatalf("签发新许可失败: %v", err)
	}
	if latest.ID <= old.ID {
		t.Fatalf("新许可 id 应大于旧许可，实际 old=%d latest=%d", old.ID, latest.ID)
	}

	got, err := db.Repos().GetPermitByWindow(ctx, windowID)
	if err != nil {
		t.Fatalf("按窗口查询许可失败: %v", err)
	}
	// 必须返回最新记录：签发人与有效期与现场一致。
	if got.ID != latest.ID {
		t.Fatalf("按窗口读取许可应返回最新记录 id=%d，实际返回较早记录 id=%d", latest.ID, got.ID)
	}
	if got.IssuedBy != latest.IssuedBy || got.ExpiresAt != latest.ExpiresAt {
		t.Fatalf("许可签发人或有效期与现场不符: got issuer=%s expires=%d, want issuer=%s expires=%d",
			got.IssuedBy, got.ExpiresAt, latest.IssuedBy, latest.ExpiresAt)
	}
}
