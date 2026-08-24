package sqlite_test

import (
	"context"
	"errors"
	"path/filepath"
	"testing"

	"hwj-gowork-109/internal/domain"
	"hwj-gowork-109/internal/sqlite"
)

func openTestDB(t *testing.T) *sqlite.DB {
	t.Helper()
	db, err := sqlite.Open(filepath.Join(t.TempDir(), "tx.db"))
	if err != nil {
		t.Fatalf("打开数据库失败: %v", err)
	}
	t.Cleanup(func() { _ = db.Close() })
	return db
}

// TestTxRollback 事务内写入后返回错误，所有写入必须完整回滚。
func TestTxRollback(t *testing.T) {
	db := openTestDB(t)
	ctx := context.Background()
	line, err := db.Repos().CreateLine(ctx, "L1", "一号线", 1000)
	if err != nil {
		t.Fatalf("建线失败: %v", err)
	}
	sentinel := errors.New("强制回滚")
	err = db.WithinTx(ctx, func(tx *sqlite.Repos) error {
		if _, err := tx.CreateSection(ctx, &domain.Section{
			LineID: line.ID, Code: "S1", Name: "A-B", StartKM: 0, EndKM: 2,
			Status: domain.SectionStatusEnabled, CreatedAt: 1000,
		}); err != nil {
			return err
		}
		return sentinel
	})
	if !errors.Is(err, sentinel) {
		t.Fatalf("应返回原始错误，实际 %v", err)
	}
	sections, err := db.Repos().ListSections(ctx, sqlite.SectionFilter{LineID: line.ID}, 0, 10)
	if err != nil {
		t.Fatalf("查询失败: %v", err)
	}
	if len(sections) != 0 {
		t.Fatalf("回滚后不应存在区间，实际 %d 条", len(sections))
	}
}

// TestTxCommit 事务正常提交后数据可见。
func TestTxCommit(t *testing.T) {
	db := openTestDB(t)
	ctx := context.Background()
	line, _ := db.Repos().CreateLine(ctx, "L1", "一号线", 1000)
	err := db.WithinTx(ctx, func(tx *sqlite.Repos) error {
		_, err := tx.CreateSection(ctx, &domain.Section{
			LineID: line.ID, Code: "S1", Name: "A-B", StartKM: 0, EndKM: 2,
			Status: domain.SectionStatusEnabled, CreatedAt: 1000,
		})
		return err
	})
	if err != nil {
		t.Fatalf("提交失败: %v", err)
	}
	sections, _ := db.Repos().ListSections(ctx, sqlite.SectionFilter{LineID: line.ID}, 0, 10)
	if len(sections) != 1 {
		t.Fatalf("提交后应存在 1 条区间，实际 %d", len(sections))
	}
}

// TestUniqueViolation 唯一约束映射为 ErrDuplicate。
func TestUniqueViolation(t *testing.T) {
	db := openTestDB(t)
	ctx := context.Background()
	if _, err := db.Repos().CreateLine(ctx, "L1", "一号线", 1000); err != nil {
		t.Fatalf("建线失败: %v", err)
	}
	if _, err := db.Repos().CreateLine(ctx, "L1", "一号线副本", 1001); err != sqlite.ErrDuplicate {
		t.Fatalf("重复编码应返回 ErrDuplicate，实际 %v", err)
	}
}

// TestNotFound 查询不存在记录返回 ErrNotFound。
func TestNotFound(t *testing.T) {
	db := openTestDB(t)
	if _, err := db.Repos().GetLine(context.Background(), 999); err != sqlite.ErrNotFound {
		t.Fatalf("应返回 ErrNotFound，实际 %v", err)
	}
}

// TestRejectMemoryPath 禁止 :memory: 路径。
func TestRejectMemoryPath(t *testing.T) {
	if _, err := sqlite.Open(":memory:"); err == nil {
		t.Fatal(":memory: 路径应被拒绝")
	}
}

// TestRestartPersistence 数据在关闭重开后保持。
func TestRestartPersistence(t *testing.T) {
	path := filepath.Join(t.TempDir(), "persist.db")
	ctx := context.Background()
	db1, err := sqlite.Open(path)
	if err != nil {
		t.Fatalf("打开失败: %v", err)
	}
	if _, err := db1.Repos().CreateLine(ctx, "L1", "一号线", 1000); err != nil {
		t.Fatalf("建线失败: %v", err)
	}
	_ = db1.Close()

	db2, err := sqlite.Open(path)
	if err != nil {
		t.Fatalf("重开失败: %v", err)
	}
	defer db2.Close()
	line, err := db2.Repos().GetLine(ctx, 1)
	if err != nil || line.Name != "一号线" {
		t.Fatalf("重启后数据应保留: %v", err)
	}
}
