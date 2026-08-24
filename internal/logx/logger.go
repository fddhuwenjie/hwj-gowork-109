// Package logx 提供结构化 JSON 日志。
package logx

import (
	"encoding/json"
	"io"
	"os"
	"sync"
	"time"
)

// Level 日志级别。
type Level int

const (
	LevelDebug Level = iota
	LevelInfo
	LevelWarn
	LevelError
)

func (l Level) String() string {
	switch l {
	case LevelDebug:
		return "debug"
	case LevelInfo:
		return "info"
	case LevelWarn:
		return "warn"
	case LevelError:
		return "error"
	}
	return "unknown"
}

// ParseLevel 解析级别字符串，未知值按 info 处理。
func ParseLevel(s string) Level {
	switch s {
	case "debug":
		return LevelDebug
	case "warn":
		return LevelWarn
	case "error":
		return LevelError
	}
	return LevelInfo
}

// Logger 结构化日志器，线程安全。
type Logger struct {
	mu  sync.Mutex
	out io.Writer
	min Level
}

// New 创建输出到 w 的日志器。
func New(out io.Writer, min Level) *Logger {
	if out == nil {
		out = os.Stdout
	}
	return &Logger{out: out, min: min}
}

// Default 返回输出到标准输出的 info 日志器。
func Default() *Logger { return New(os.Stdout, LevelInfo) }

// With 返回附加固定字段的子日志器。
func (l *Logger) With(fields map[string]any) *Entry {
	return &Entry{logger: l, fields: fields}
}

func (l *Logger) log(level Level, msg string, fields map[string]any) {
	if level < l.min {
		return
	}
	rec := map[string]any{
		"ts":    time.Now().UTC().Format(time.RFC3339Nano),
		"level": level.String(),
		"msg":   msg,
	}
	for k, v := range fields {
		rec[k] = v
	}
	buf, err := json.Marshal(rec)
	if err != nil {
		return
	}
	l.mu.Lock()
	defer l.mu.Unlock()
	_, _ = l.out.Write(append(buf, '\n'))
}

// Debug 输出 debug 日志。
func (l *Logger) Debug(msg string, fields map[string]any) { l.log(LevelDebug, msg, fields) }

// Info 输出 info 日志。
func (l *Logger) Info(msg string, fields map[string]any) { l.log(LevelInfo, msg, fields) }

// Warn 输出 warn 日志。
func (l *Logger) Warn(msg string, fields map[string]any) { l.log(LevelWarn, msg, fields) }

// Error 输出 error 日志。
func (l *Logger) Error(msg string, fields map[string]any) { l.log(LevelError, msg, fields) }

// Entry 带固定字段的日志入口。
type Entry struct {
	logger *Logger
	fields map[string]any
}

func (e *Entry) merge(extra map[string]any) map[string]any {
	merged := make(map[string]any, len(e.fields)+len(extra))
	for k, v := range e.fields {
		merged[k] = v
	}
	for k, v := range extra {
		merged[k] = v
	}
	return merged
}

// Debug 输出 debug 日志。
func (e *Entry) Debug(msg string, fields map[string]any) {
	e.logger.log(LevelDebug, msg, e.merge(fields))
}

// Info 输出 info 日志。
func (e *Entry) Info(msg string, fields map[string]any) {
	e.logger.log(LevelInfo, msg, e.merge(fields))
}

// Warn 输出 warn 日志。
func (e *Entry) Warn(msg string, fields map[string]any) {
	e.logger.log(LevelWarn, msg, e.merge(fields))
}

// Error 输出 error 日志。
func (e *Entry) Error(msg string, fields map[string]any) {
	e.logger.log(LevelError, msg, e.merge(fields))
}
