package sqlite

import (
	"context"
	"database/sql"

	"hwj-gowork-109/internal/domain"
)

// JobFilter 作业查询过滤。
type JobFilter struct {
	Status string
	Type   string
}

const jobCols = `id, type, payload_json, run_at, status, attempts, max_attempts, last_error, created_at, updated_at`

func scanJob(row interface{ Scan(...any) error }) (*domain.Job, error) {
	var j domain.Job
	err := row.Scan(&j.ID, &j.Type, &j.PayloadJSON, &j.RunAt, &j.Status,
		&j.Attempts, &j.MaxAttempts, &j.LastError, &j.CreatedAt, &j.UpdatedAt)
	if err != nil {
		return nil, err
	}
	return &j, nil
}

// EnqueueJob 入队后台作业。
func (r *Repos) EnqueueJob(ctx context.Context, j *domain.Job) (*domain.Job, error) {
	now := j.CreatedAt
	if j.MaxAttempts <= 0 {
		j.MaxAttempts = 3
	}
	id, err := execInsert(ctx, r.q,
		`INSERT INTO jobs(type, payload_json, run_at, status, attempts, max_attempts, created_at, updated_at)
		 VALUES(?,?,?,?,0,?,?,?)`,
		j.Type, j.PayloadJSON, j.RunAt, domain.JobStatusPending, j.MaxAttempts, now, now)
	if err != nil {
		return nil, err
	}
	j.ID = id
	j.Status = domain.JobStatusPending
	j.UpdatedAt = now
	return j, nil
}

// GetJob 按 ID 查询作业。
func (r *Repos) GetJob(ctx context.Context, id int64) (*domain.Job, error) {
	j, err := scanJob(r.q.QueryRowContext(ctx,
		`SELECT `+jobCols+` FROM jobs WHERE id = ?`, id))
	if err != nil {
		if err == sql.ErrNoRows {
			return nil, ErrNotFound
		}
		return nil, err
	}
	return j, nil
}

// ListJobs 稳定分页查询作业。
func (r *Repos) ListJobs(ctx context.Context, f JobFilter, cursor int64, limit int) ([]domain.Job, error) {
	where, args := []string{}, []any{}
	if f.Status != "" {
		where = append(where, "status = ?")
		args = append(args, f.Status)
	}
	if f.Type != "" {
		where = append(where, "type = ?")
		args = append(args, f.Type)
	}
	items := []domain.Job{}
	err := listQuery(ctx, r.q, `SELECT `+jobCols+` FROM jobs`,
		where, args, cursor, limit, func(rows *sql.Rows) error {
			for rows.Next() {
				j, err := scanJob(rows)
				if err != nil {
					return err
				}
				items = append(items, *j)
			}
			return nil
		})
	return items, err
}

// DueJobs 领取到期作业：将 pending 且 run_at <= now 的作业标记为 running 后返回。
// 标记与读取在同一事务中执行，避免并发调度重复领取。
func (d *DB) DueJobs(ctx context.Context, nowMs int64, limit int) ([]domain.Job, error) {
	var out []domain.Job
	err := d.WithinTx(ctx, func(tx *Repos) error {
		rows, err := tx.q.QueryContext(ctx,
			`SELECT `+jobCols+` FROM jobs WHERE status = ? AND run_at <= ? ORDER BY id ASC LIMIT ?`,
			domain.JobStatusPending, nowMs, limit)
		if err != nil {
			return err
		}
		var jobs []domain.Job
		for rows.Next() {
			j, err := scanJob(rows)
			if err != nil {
				rows.Close()
				return err
			}
			jobs = append(jobs, *j)
		}
		rows.Close()
		if err := rows.Err(); err != nil {
			return err
		}
		for i := range jobs {
			if err := execUpdate(ctx, tx.q,
				`UPDATE jobs SET status = ?, attempts = attempts + 1, updated_at = ?
				 WHERE id = ? AND status = ?`,
				domain.JobStatusRunning, nowMs, jobs[i].ID, domain.JobStatusPending); err != nil {
				return err
			}
			// 内存副本同步为领取后的状态，供处理器与退避计算使用。
			jobs[i].Status = domain.JobStatusRunning
			jobs[i].Attempts++
		}
		out = jobs
		return nil
	})
	return out, err
}

// FinishJob 作业成功完成。
func (r *Repos) FinishJob(ctx context.Context, id, now int64) error {
	return execUpdate(ctx, r.q,
		`UPDATE jobs SET status = ?, updated_at = ? WHERE id = ? AND status = ?`,
		domain.JobStatusDone, now, id, domain.JobStatusRunning)
}

// FailJob 作业失败：未达到最大次数则回退为 pending 并延后重试，否则置为 failed。
func (r *Repos) FailJob(ctx context.Context, id int64, runAt int64, errMsg string, now int64) error {
	res, err := r.q.ExecContext(ctx,
		`UPDATE jobs SET status = CASE WHEN attempts >= max_attempts THEN ? ELSE ? END,
		 run_at = ?, last_error = ?, updated_at = ?
		 WHERE id = ? AND status = ?`,
		domain.JobStatusFailed, domain.JobStatusPending, runAt, errMsg, now,
		id, domain.JobStatusRunning)
	if err != nil {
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

// ResetRunningJobs 重启恢复：将 running 作业复位为 pending。
func (d *DB) ResetRunningJobs(ctx context.Context, now int64) (int64, error) {
	res, err := d.sqlDB.ExecContext(ctx,
		`UPDATE jobs SET status = ?, updated_at = ? WHERE status = ?`,
		domain.JobStatusPending, now, domain.JobStatusRunning)
	if err != nil {
		return 0, err
	}
	return res.RowsAffected()
}
