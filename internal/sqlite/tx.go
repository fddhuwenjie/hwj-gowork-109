package sqlite

import (
	"context"
	"database/sql"
	"errors"
	"fmt"
)

// ErrNotFound 记录不存在。
var ErrNotFound = errors.New("记录不存在")

// ErrVersionConflict 乐观锁冲突。
var ErrVersionConflict = errors.New("版本冲突")

// ErrDuplicate 唯一约束冲突。
var ErrDuplicate = errors.New("唯一约束冲突")

// WithinTx 在真实 SQLite 事务中执行 fn。
// fn 返回 error 时完整回滚，panic 时回滚并重新抛出。
func (d *DB) WithinTx(ctx context.Context, fn func(tx *Repos) error) error {
	sqlTx, err := d.sqlDB.BeginTx(ctx, nil)
	if err != nil {
		return fmt.Errorf("开启事务失败: %w", err)
	}
	tx := &Repos{q: sqlTx}
	if err := fn(tx); err != nil {
		if rbErr := sqlTx.Rollback(); rbErr != nil {
			return fmt.Errorf("回滚失败: %w (原错误: %v)", rbErr, err)
		}
		return err
	}
	if err := sqlTx.Commit(); err != nil {
		return fmt.Errorf("提交事务失败: %w", err)
	}
	return nil
}

// scanOne 执行查询并扫描单行；无行返回 ErrNotFound。
func scanOne(row *sql.Row, dest ...any) error {
	if err := row.Scan(dest...); err != nil {
		if errors.Is(err, sql.ErrNoRows) {
			return ErrNotFound
		}
		return err
	}
	return nil
}

// execUpdate 执行更新并校验影响行数；0 行视为乐观锁冲突。
func execUpdate(ctx context.Context, q Querier, query string, args ...any) error {
	res, err := q.ExecContext(ctx, query, args...)
	if err != nil {
		if isUniqueViolation(err) {
			return ErrDuplicate
		}
		return err
	}
	n, err := res.RowsAffected()
	if err != nil {
		return err
	}
	if n == 0 {
		return ErrVersionConflict
	}
	return nil
}

// execInsert 执行插入并返回自增主键。
func execInsert(ctx context.Context, q Querier, query string, args ...any) (int64, error) {
	res, err := q.ExecContext(ctx, query, args...)
	if err != nil {
		if isUniqueViolation(err) {
			return 0, ErrDuplicate
		}
		return 0, err
	}
	return res.LastInsertId()
}

// boolToInt 布尔转 SQLite 整数。
func boolToInt(b bool) int {
	if b {
		return 1
	}
	return 0
}

// listQuery 组合稳定分页查询：按 id 升序，cursor 之后，取 limit+1 条判断 has_more。
func listQuery(ctx context.Context, q Querier, base string, where []string, args []any,
	cursor int64, limit int, scan func(rows *sql.Rows) error) error {
	if cursor > 0 {
		where = append(where, "id > ?")
		args = append(args, cursor)
	}
	sqlText := base
	if len(where) > 0 {
		sqlText += " WHERE " + joinWhere(where)
	}
	sqlText += " ORDER BY id ASC LIMIT ?"
	args = append(args, limit+1)
	rows, err := q.QueryContext(ctx, sqlText, args...)
	if err != nil {
		return err
	}
	defer rows.Close()
	if err := scan(rows); err != nil {
		return err
	}
	return rows.Err()
}

func joinWhere(where []string) string {
	out := where[0]
	for _, w := range where[1:] {
		out += " AND " + w
	}
	return out
}
