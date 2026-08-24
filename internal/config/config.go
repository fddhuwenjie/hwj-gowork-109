// Package config 负责从环境变量加载服务配置。
package config

import (
	"fmt"
	"os"
	"strconv"
	"strings"
)

// Config 服务运行配置。
type Config struct {
	// Port HTTP 监听端口。
	Port int
	// DBPath SQLite 数据库文件路径，禁止 ":memory:"。
	DBPath string
	// LogLevel 日志级别：debug/info/warn/error。
	LogLevel string
	// JobIntervalMS 后台作业轮询间隔（毫秒）。
	JobIntervalMS int
	// ShutdownTimeoutSec 优雅关闭等待秒数。
	ShutdownTimeoutSec int
}

// Default 返回默认配置。
func Default() Config {
	return Config{
		Port:               8080,
		DBPath:             "./data/catenary.db",
		LogLevel:           "info",
		JobIntervalMS:      1000,
		ShutdownTimeoutSec: 10,
	}
}

// Load 从环境变量读取配置并做合法性校验。
func Load() (Config, error) {
	cfg := Default()
	if v := strings.TrimSpace(os.Getenv("PORT")); v != "" {
		n, err := strconv.Atoi(v)
		if err != nil || n <= 0 || n > 65535 {
			return cfg, fmt.Errorf("PORT 非法: %q", v)
		}
		cfg.Port = n
	}
	if v := strings.TrimSpace(os.Getenv("DB_PATH")); v != "" {
		cfg.DBPath = v
	}
	if strings.Contains(cfg.DBPath, ":memory:") {
		return cfg, fmt.Errorf("DB_PATH 不允许使用 :memory:，必须持久化到文件")
	}
	if v := strings.TrimSpace(os.Getenv("LOG_LEVEL")); v != "" {
		switch v {
		case "debug", "info", "warn", "error":
			cfg.LogLevel = v
		default:
			return cfg, fmt.Errorf("LOG_LEVEL 非法: %q", v)
		}
	}
	if v := strings.TrimSpace(os.Getenv("JOB_INTERVAL_MS")); v != "" {
		n, err := strconv.Atoi(v)
		if err != nil || n < 50 {
			return cfg, fmt.Errorf("JOB_INTERVAL_MS 非法: %q", v)
		}
		cfg.JobIntervalMS = n
	}
	if v := strings.TrimSpace(os.Getenv("SHUTDOWN_TIMEOUT_SEC")); v != "" {
		n, err := strconv.Atoi(v)
		if err != nil || n <= 0 {
			return cfg, fmt.Errorf("SHUTDOWN_TIMEOUT_SEC 非法: %q", v)
		}
		cfg.ShutdownTimeoutSec = n
	}
	return cfg, nil
}
