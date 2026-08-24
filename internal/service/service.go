// Package service 业务服务层：编排业务链、划定事务边界、写入审计并入队后台作业。
package service

import (
	"errors"

	"hwj-gowork-109/internal/clock"
	"hwj-gowork-109/internal/httpx"
	"hwj-gowork-109/internal/logx"
	"hwj-gowork-109/internal/sqlite"
)

// Service 业务服务集合，按文件划分领域职责。
type Service struct {
	db  *sqlite.DB
	clk clock.Clock
	log *logx.Logger
}

// New 创建业务服务。
func New(db *sqlite.DB, clk clock.Clock, logger *logx.Logger) *Service {
	if logger == nil {
		logger = logx.Default()
	}
	return &Service{db: db, clk: clk, log: logger}
}

// DB 暴露底层数据库（供后台作业使用）。
func (s *Service) DB() *sqlite.DB { return s.db }

// Clock 暴露时钟。
func (s *Service) Clock() clock.Clock { return s.clk }

func (s *Service) now() int64 { return clock.Millis(s.clk) }

// mapErr 将仓储错误映射为统一 API 错误。
func mapErr(err error) error {
	switch {
	case err == nil:
		return nil
	case errors.Is(err, sqlite.ErrNotFound):
		return httpx.NotFound("资源不存在")
	case errors.Is(err, sqlite.ErrVersionConflict):
		return httpx.VersionConflict("版本冲突或状态已变化，请刷新后重试")
	case errors.Is(err, sqlite.ErrDuplicate):
		return httpx.StateConflict("唯一性冲突：相同标识的记录已存在")
	default:
		var apiErr *httpx.APIError
		if errors.As(err, &apiErr) {
			return err
		}
		return httpx.Internal(err)
	}
}

// transitionErr 状态机错误转换。
func transitionErr(err error) error {
	return httpx.StateConflict(err.Error())
}
