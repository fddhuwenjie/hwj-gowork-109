// Package sqlite 基于 database/sql 与嵌入式 SQLite 实现持久化仓储层。
package sqlite

import (
	"context"
	"database/sql"
	"fmt"
	"os"
	"path/filepath"
	"strings"

	_ "modernc.org/sqlite"
)

// DB 包装 *sql.DB 并提供事务入口。
type DB struct {
	sqlDB *sql.DB
	path  string
}

// Open 打开（必要时创建）SQLite 数据库并完成迁移。
// path 必须为真实文件路径，禁止 ":memory:"。
func Open(path string) (*DB, error) {
	if strings.Contains(path, ":memory:") {
		return nil, fmt.Errorf("禁止使用 :memory:，必须持久化到文件")
	}
	if dir := filepath.Dir(path); dir != "." && dir != "" {
		if err := os.MkdirAll(dir, 0o755); err != nil {
			return nil, fmt.Errorf("创建数据库目录失败: %w", err)
		}
	}
	dsn := fmt.Sprintf("file:%s?_pragma=busy_timeout(5000)&_pragma=journal_mode(WAL)&_pragma=foreign_keys(1)", path)
	sqlDB, err := sql.Open("sqlite", dsn)
	if err != nil {
		return nil, fmt.Errorf("打开数据库失败: %w", err)
	}
	// SQLite 写入为单写者，限制连接数避免 database is locked。
	sqlDB.SetMaxOpenConns(1)
	db := &DB{sqlDB: sqlDB, path: path}
	if err := db.Ping(context.Background()); err != nil {
		_ = sqlDB.Close()
		return nil, fmt.Errorf("数据库探活失败: %w", err)
	}
	if err := db.migrate(context.Background()); err != nil {
		_ = sqlDB.Close()
		return nil, fmt.Errorf("数据库迁移失败: %w", err)
	}
	return db, nil
}

// Path 返回数据库文件路径。
func (d *DB) Path() string { return d.path }

// Ping 数据库探活。
func (d *DB) Ping(ctx context.Context) error { return d.sqlDB.PingContext(ctx) }

// Close 关闭数据库。
func (d *DB) Close() error { return d.sqlDB.Close() }

// Repos 返回绑定到连接池的仓储集合（非事务）。
func (d *DB) Repos() *Repos { return &Repos{q: d.sqlDB} }

// Querier 抽象 *sql.DB 与 *sql.Tx 的共同能力。
type Querier interface {
	ExecContext(ctx context.Context, query string, args ...any) (sql.Result, error)
	QueryContext(ctx context.Context, query string, args ...any) (*sql.Rows, error)
	QueryRowContext(ctx context.Context, query string, args ...any) *sql.Row
}
