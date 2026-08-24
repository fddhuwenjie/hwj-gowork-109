// 轨道交通接触网检修封锁、验电与送电开通服务入口。
package main

import (
	"context"
	"fmt"
	"net/http"
	"os"
	"os/signal"
	"syscall"
	"time"

	"hwj-gowork-109/internal/clock"
	"hwj-gowork-109/internal/config"
	"hwj-gowork-109/internal/httpapi"
	"hwj-gowork-109/internal/jobs"
	"hwj-gowork-109/internal/logx"
	"hwj-gowork-109/internal/service"
	"hwj-gowork-109/internal/sqlite"
	"hwj-gowork-109/internal/webui"
)

func main() {
	if err := run(); err != nil {
		fmt.Fprintln(os.Stderr, "服务启动失败:", err)
		os.Exit(1)
	}
}

func run() error {
	cfg, err := config.Load()
	if err != nil {
		return err
	}
	logger := logx.New(os.Stdout, logx.ParseLevel(cfg.LogLevel))

	db, err := sqlite.Open(cfg.DBPath)
	if err != nil {
		return err
	}
	logger.Info("数据库已就绪", map[string]any{"path": cfg.DBPath})

	clk := clock.Real{}
	svc := service.New(db, clk, logger)

	// 后台作业装配。
	deps := &jobs.Deps{DB: db, Clock: clk, Log: logger}
	scheduler := jobs.NewScheduler(deps, time.Duration(cfg.JobIntervalMS)*time.Millisecond)
	scheduler.RegisterScanner(jobs.ScanWindowExpiring(30 * 60 * 1000))
	scheduler.RegisterScanner(jobs.ScanBlockadeTimeout)
	scheduler.RegisterScanner(jobs.ScanDefectEscalation(24))
	scheduler.RegisterScanner(jobs.ScanPermitExpiry)
	scheduler.RegisterScanner(jobs.ScanGroundingExpiring(60))
	if err := scheduler.Recover(context.Background()); err != nil {
		return fmt.Errorf("作业恢复失败: %w", err)
	}

	server := httpapi.NewServer(svc, db, logger)
	webui.Register(server.Router)

	httpServer := &http.Server{
		Addr:              fmt.Sprintf(":%d", cfg.Port),
		Handler:           server.Handler(),
		ReadHeaderTimeout: 5 * time.Second,
	}

	ctx, stop := signal.NotifyContext(context.Background(), syscall.SIGINT, syscall.SIGTERM)
	defer stop()

	scheduler.Start(ctx)
	logger.Info("后台作业调度已启动", map[string]any{"interval_ms": cfg.JobIntervalMS})

	errCh := make(chan error, 1)
	go func() {
		logger.Info("HTTP 服务已启动", map[string]any{"port": cfg.Port})
		if err := httpServer.ListenAndServe(); err != nil && err != http.ErrServerClosed {
			errCh <- err
		}
	}()

	select {
	case err := <-errCh:
		scheduler.Stop()
		_ = db.Close()
		return err
	case <-ctx.Done():
		logger.Info("收到关闭信号，开始优雅关闭", nil)
	}

	scheduler.Stop()
	shutdownCtx, cancel := context.WithTimeout(context.Background(),
		time.Duration(cfg.ShutdownTimeoutSec)*time.Second)
	defer cancel()
	if err := httpServer.Shutdown(shutdownCtx); err != nil {
		logger.Error("HTTP 优雅关闭失败", map[string]any{"error": err.Error()})
	}
	if err := db.Close(); err != nil {
		logger.Error("数据库关闭失败", map[string]any{"error": err.Error()})
	}
	logger.Info("服务已关闭", nil)
	return nil
}
