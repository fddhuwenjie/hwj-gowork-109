// Package jobs 后台作业：持久化调度、失败重试与重启恢复。
package jobs

import (
	"context"
	"sync"
	"time"

	"hwj-gowork-109/internal/clock"
	"hwj-gowork-109/internal/domain"
	"hwj-gowork-109/internal/logx"
	"hwj-gowork-109/internal/sqlite"
)

// Handler 一次性作业处理器。
type Handler func(ctx context.Context, d *Deps, job *domain.Job) error

// Deps 作业处理器依赖。
type Deps struct {
	DB    *sqlite.DB
	Clock clock.Clock
	Log   *logx.Logger
	// Scanners 周期扫描器，每 tick 执行。
	Scanners []Scanner
}

// Scanner 周期扫描器（天窗临期、封锁超时、缺陷升级、许可到期等）。
type Scanner func(ctx context.Context, d *Deps) error

// Scheduler 后台作业调度器。
type Scheduler struct {
	deps     *Deps
	interval time.Duration
	handlers map[string]Handler
	stopCh   chan struct{}
	wg       sync.WaitGroup
	mu       sync.Mutex
	started  bool
}

// NewScheduler 创建调度器。
func NewScheduler(deps *Deps, interval time.Duration) *Scheduler {
	if interval <= 0 {
		interval = time.Second
	}
	s := &Scheduler{
		deps:     deps,
		interval: interval,
		handlers: map[string]Handler{},
		stopCh:   make(chan struct{}),
	}
	s.Register(domain.JobTypeRetryProbe, RetryProbeHandler)
	return s
}

// Register 注册作业处理器。
func (s *Scheduler) Register(jobType string, h Handler) {
	s.handlers[jobType] = h
}

// RegisterScanner 注册周期扫描器。
func (s *Scheduler) RegisterScanner(sc Scanner) {
	s.deps.Scanners = append(s.deps.Scanners, sc)
}

// Recover 重启恢复：将中断的 running 作业复位为 pending。
func (s *Scheduler) Recover(ctx context.Context) error {
	n, err := s.deps.DB.ResetRunningJobs(ctx, clock.Millis(s.deps.Clock))
	if err != nil {
		return err
	}
	if n > 0 {
		s.deps.Log.Info("作业重启恢复", map[string]any{"reset_running": n})
	}
	return nil
}

// Start 启动调度循环（幂等）。
func (s *Scheduler) Start(ctx context.Context) {
	s.mu.Lock()
	if s.started {
		s.mu.Unlock()
		return
	}
	s.started = true
	s.mu.Unlock()
	s.wg.Add(1)
	go func() {
		defer s.wg.Done()
		ticker := time.NewTicker(s.interval)
		defer ticker.Stop()
		for {
			select {
			case <-s.stopCh:
				return
			case <-ctx.Done():
				return
			case <-ticker.C:
				if err := s.RunOnce(ctx); err != nil {
					s.deps.Log.Warn("作业轮询出错", map[string]any{"error": err.Error()})
				}
			}
		}
	}()
}

// Stop 停止调度循环。
func (s *Scheduler) Stop() {
	s.mu.Lock()
	if !s.started {
		s.mu.Unlock()
		return
	}
	s.started = false
	s.mu.Unlock()
	close(s.stopCh)
	s.wg.Wait()
}

// RunOnce 执行一轮：先跑周期扫描器，再处理到期作业。
func (s *Scheduler) RunOnce(ctx context.Context) error {
	for _, sc := range s.deps.Scanners {
		if err := sc(ctx, s.deps); err != nil {
			s.deps.Log.Warn("周期扫描器出错", map[string]any{"error": err.Error()})
		}
	}
	return s.runDueJobs(ctx)
}

func (s *Scheduler) runDueJobs(ctx context.Context) error {
	now := clock.Millis(s.deps.Clock)
	due, err := s.deps.DB.DueJobs(ctx, now, 20)
	if err != nil {
		return err
	}
	for _, job := range due {
		s.process(ctx, job)
	}
	return nil
}

func (s *Scheduler) process(ctx context.Context, job domain.Job) {
	h, ok := s.handlers[job.Type]
	if !ok {
		s.failOrRetry(ctx, &job, errString("未注册的作业类型: "+job.Type))
		return
	}
	j := job
	if err := h(ctx, s.deps, &j); err != nil {
		s.failOrRetry(ctx, &j, err)
		return
	}
	if err := s.deps.DB.Repos().FinishJob(ctx, j.ID, clock.Millis(s.deps.Clock)); err != nil {
		s.deps.Log.Warn("作业完成标记失败", map[string]any{"job_id": j.ID, "error": err.Error()})
	}
}

// failOrRetry 失败处理：未达最大次数按退避重试，否则置为 failed。
func (s *Scheduler) failOrRetry(ctx context.Context, job *domain.Job, cause error) {
	now := clock.Millis(s.deps.Clock)
	backoff := time.Duration(job.Attempts) * 2 * time.Second
	retryAt := now + backoff.Milliseconds()
	if err := s.deps.DB.Repos().FailJob(ctx, job.ID, retryAt, cause.Error(), now); err != nil {
		s.deps.Log.Warn("作业失败标记失败", map[string]any{"job_id": job.ID, "error": err.Error()})
	}
	s.deps.Log.Warn("作业执行失败", map[string]any{
		"job_id": job.ID, "type": job.Type, "attempts": job.Attempts, "error": cause.Error(),
	})
}

type errString string

func (e errString) Error() string { return string(e) }
