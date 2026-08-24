package jobs_test

import (
	"context"
	"path/filepath"
	"testing"
	"time"

	"hwj-gowork-109/internal/clock"
	"hwj-gowork-109/internal/domain"
	"hwj-gowork-109/internal/jobs"
	"hwj-gowork-109/internal/logx"
	"hwj-gowork-109/internal/service"
	"hwj-gowork-109/internal/sqlite"
)

var baseTime = time.Date(2026, 8, 23, 0, 0, 0, 0, time.UTC)

func newDeps(t *testing.T) (*sqlite.DB, *clock.Manual, *jobs.Scheduler, *service.Service) {
	t.Helper()
	path := filepath.Join(t.TempDir(), "jobs.db")
	db, err := sqlite.Open(path)
	if err != nil {
		t.Fatalf("打开数据库失败: %v", err)
	}
	t.Cleanup(func() { _ = db.Close() })
	clk := clock.NewManual(baseTime)
	deps := &jobs.Deps{DB: db, Clock: clk, Log: logx.Default()}
	sched := jobs.NewScheduler(deps, time.Second)
	return db, clk, sched, service.New(db, clk, nil)
}

func enqueue(t *testing.T, db *sqlite.DB, clk *clock.Manual, payload string, maxAttempts int) *domain.Job {
	t.Helper()
	job, err := db.Repos().EnqueueJob(context.Background(), &domain.Job{
		Type: domain.JobTypeRetryProbe, PayloadJSON: payload,
		RunAt: clk.Now().UnixMilli(), MaxAttempts: maxAttempts, CreatedAt: clk.Now().UnixMilli(),
	})
	if err != nil {
		t.Fatalf("作业入队失败: %v", err)
	}
	return job
}

// TestJobRetry 失败作业按退避重试，最终成功。
func TestJobRetry(t *testing.T) {
	db, clk, sched, _ := newDeps(t)
	ctx := context.Background()
	job := enqueue(t, db, clk, `{"fail_times":2}`, 5)

	// 第 1 次执行：失败，回退为 pending。
	if err := sched.RunOnce(ctx); err != nil {
		t.Fatalf("RunOnce 失败: %v", err)
	}
	j, _ := db.Repos().GetJob(ctx, job.ID)
	if j.Status != domain.JobStatusPending || j.Attempts != 1 {
		t.Fatalf("第 1 次失败后应为 pending/attempts=1，实际 %s/%d", j.Status, j.Attempts)
	}
	// 未到退避时间，不执行。
	if err := sched.RunOnce(ctx); err != nil {
		t.Fatalf("RunOnce 失败: %v", err)
	}
	j, _ = db.Repos().GetJob(ctx, job.ID)
	if j.Attempts != 1 {
		t.Fatalf("退避期间不应执行，attempts=%d", j.Attempts)
	}
	// 第 2 次执行：仍失败。
	clk.Advance(3 * time.Second)
	_ = sched.RunOnce(ctx)
	j, _ = db.Repos().GetJob(ctx, job.ID)
	if j.Status != domain.JobStatusPending || j.Attempts != 2 {
		t.Fatalf("第 2 次失败后应为 pending/attempts=2，实际 %s/%d", j.Status, j.Attempts)
	}
	// 第 3 次执行：成功。
	clk.Advance(5 * time.Second)
	_ = sched.RunOnce(ctx)
	j, _ = db.Repos().GetJob(ctx, job.ID)
	if j.Status != domain.JobStatusDone || j.Attempts != 3 {
		t.Fatalf("第 3 次应成功，实际 %s/%d", j.Status, j.Attempts)
	}
}

// TestJobMaxAttempts 超过最大次数后置为 failed。
func TestJobMaxAttempts(t *testing.T) {
	db, clk, sched, _ := newDeps(t)
	ctx := context.Background()
	job := enqueue(t, db, clk, `{"fail_times":99}`, 2)
	_ = sched.RunOnce(ctx)
	clk.Advance(3 * time.Second)
	_ = sched.RunOnce(ctx)
	j, _ := db.Repos().GetJob(ctx, job.ID)
	if j.Status != domain.JobStatusFailed {
		t.Fatalf("达到最大次数应为 failed，实际 %s", j.Status)
	}
}

// TestRestartRecovery 进程重启后 running 作业复位并继续执行。
func TestRestartRecovery(t *testing.T) {
	ctx := context.Background()
	path := filepath.Join(t.TempDir(), "restart.db")
	clk := clock.NewManual(baseTime)

	db1, err := sqlite.Open(path)
	if err != nil {
		t.Fatalf("打开数据库失败: %v", err)
	}
	job, err := db1.Repos().EnqueueJob(ctx, &domain.Job{
		Type: domain.JobTypeRetryProbe, PayloadJSON: `{"fail_times":0}`,
		RunAt: clk.Now().UnixMilli(), CreatedAt: clk.Now().UnixMilli(),
	})
	if err != nil {
		t.Fatalf("入队失败: %v", err)
	}
	// 模拟崩溃：作业被领取为 running 后进程退出（未完成）。
	due, err := db1.DueJobs(ctx, clk.Now().UnixMilli(), 10)
	if err != nil || len(due) != 1 {
		t.Fatalf("领取到期作业失败: %v", err)
	}
	j, _ := db1.Repos().GetJob(ctx, job.ID)
	if j.Status != domain.JobStatusRunning {
		t.Fatalf("领取后应为 running，实际 %s", j.Status)
	}
	_ = db1.Close()

	// 重启：恢复并执行。
	db2, err := sqlite.Open(path)
	if err != nil {
		t.Fatalf("重启打开数据库失败: %v", err)
	}
	defer db2.Close()
	deps := &jobs.Deps{DB: db2, Clock: clk, Log: logx.Default()}
	sched := jobs.NewScheduler(deps, time.Second)
	if err := sched.Recover(ctx); err != nil {
		t.Fatalf("恢复失败: %v", err)
	}
	j, _ = db2.Repos().GetJob(ctx, job.ID)
	if j.Status != domain.JobStatusPending {
		t.Fatalf("恢复后应为 pending，实际 %s", j.Status)
	}
	if err := sched.RunOnce(ctx); err != nil {
		t.Fatalf("RunOnce 失败: %v", err)
	}
	j, _ = db2.Repos().GetJob(ctx, job.ID)
	if j.Status != domain.JobStatusDone {
		t.Fatalf("重启后作业应完成，实际 %s", j.Status)
	}
}
