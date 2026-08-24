// Package clock 提供可注入时钟，生产环境使用真实时钟，测试使用手动时钟。
package clock

import (
	"sync"
	"time"
)

// Clock 时钟接口。
type Clock interface {
	// Now 返回当前时间。
	Now() time.Time
}

// Real 真实时钟。
type Real struct{}

// Now 实现 Clock。
func (Real) Now() time.Time { return time.Now() }

// Manual 手动时钟，用于测试，可自由推进。
type Manual struct {
	mu sync.Mutex
	t  time.Time
}

// NewManual 创建以 t 为起点的手动时钟。
func NewManual(t time.Time) *Manual { return &Manual{t: t} }

// Now 实现 Clock。
func (m *Manual) Now() time.Time {
	m.mu.Lock()
	defer m.mu.Unlock()
	return m.t
}

// Advance 将时钟推进 d。
func (m *Manual) Advance(d time.Duration) {
	m.mu.Lock()
	defer m.mu.Unlock()
	m.t = m.t.Add(d)
}

// Set 直接设置当前时间。
func (m *Manual) Set(t time.Time) {
	m.mu.Lock()
	defer m.mu.Unlock()
	m.t = t
}

// Millis 返回当前时间的 Unix 毫秒表示，全系统统一使用毫秒存储时间。
func Millis(c Clock) int64 { return c.Now().UnixMilli() }
