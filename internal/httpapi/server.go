// Package httpapi 提供 HTTP JSON 接口层。
package httpapi

import (
	"context"
	"net/http"

	"hwj-gowork-109/internal/httpx"
	"hwj-gowork-109/internal/logx"
	"hwj-gowork-109/internal/service"
	"hwj-gowork-109/internal/sqlite"
)

// Server HTTP 服务。
type Server struct {
	svc    *service.Service
	db     *sqlite.DB
	logger *logx.Logger
	Router *httpx.Router
}

// NewServer 创建 HTTP 服务并注册全部路由。
func NewServer(svc *service.Service, db *sqlite.DB, logger *logx.Logger) *Server {
	s := &Server{svc: svc, db: db, logger: logger, Router: httpx.NewRouter()}
	s.Router.Use(httpx.Recover(logger))
	s.Router.Use(httpx.AccessLog(logger))
	s.registerRoutes()
	return s
}

// Handler 返回根 http.Handler。
func (s *Server) Handler() http.Handler { return s.Router }

func (s *Server) registerRoutes() {
	r := s.Router
	r.GET("/healthz", s.healthz)

	// 线路与拓扑
	r.POST("/api/v1/lines", s.idempotent(s.createLine))
	r.GET("/api/v1/lines", s.listLines)
	r.GET("/api/v1/lines/{id}", s.getLine)
	r.POST("/api/v1/lines/{id}/adjacency", s.idempotent(s.addAdjacency))
	r.POST("/api/v1/sections", s.idempotent(s.createSection))
	r.GET("/api/v1/sections", s.listSections)
	r.POST("/api/v1/power-zones", s.idempotent(s.createZone))
	r.GET("/api/v1/power-zones", s.listZones)
	r.POST("/api/v1/power-zones/{id}/sections", s.idempotent(s.bindZoneSection))
	r.GET("/api/v1/power-zones/{id}/sections", s.listZoneSections)
	r.POST("/api/v1/devices", s.idempotent(s.createDevice))
	r.GET("/api/v1/devices", s.listDevices)
	r.POST("/api/v1/devices/{id}/disable", s.idempotent(s.disableDevice))

	// 规则与计划
	r.POST("/api/v1/rule-versions", s.idempotent(s.createRuleVersion))
	r.POST("/api/v1/rule-versions/{id}/activate", s.idempotent(s.activateRuleVersion))
	r.GET("/api/v1/rule-versions", s.listRuleVersions)
	r.POST("/api/v1/plans", s.idempotent(s.createPlan))
	r.GET("/api/v1/plans", s.listPlans)
	r.GET("/api/v1/plans/{id}", s.getPlan)
	r.POST("/api/v1/plans/{id}/approve", s.idempotent(s.approvePlan))
	r.POST("/api/v1/plans/{id}/cancel", s.idempotent(s.cancelPlan))

	// 天窗与封锁
	r.POST("/api/v1/windows", s.idempotent(s.applyWindow))
	r.GET("/api/v1/windows", s.listWindows)
	r.GET("/api/v1/windows/{id}", s.getWindow)
	r.POST("/api/v1/windows/{id}/grant", s.idempotent(s.grantWindow))
	r.POST("/api/v1/windows/{id}/reject", s.idempotent(s.rejectWindow))
	r.POST("/api/v1/windows/{id}/cancel", s.idempotent(s.cancelWindow))
	r.POST("/api/v1/blockades", s.idempotent(s.issueBlockade))
	r.GET("/api/v1/blockades", s.listBlockades)
	r.GET("/api/v1/blockades/{id}", s.getBlockade)
	r.POST("/api/v1/blockades/{id}/lift", s.idempotent(s.liftBlockade))

	// 接地、作业组、缺陷、复测
	r.POST("/api/v1/groundings", s.idempotent(s.confirmGrounding))
	r.GET("/api/v1/groundings", s.listGroundings)
	r.POST("/api/v1/groundings/{id}/extend", s.idempotent(s.extendGrounding))
	r.POST("/api/v1/groundings/{id}/remove", s.idempotent(s.removeGrounding))
	r.POST("/api/v1/workgroups", s.idempotent(s.createWorkGroup))
	r.GET("/api/v1/workgroups", s.listWorkGroups)
	r.GET("/api/v1/workgroups/{id}", s.getWorkGroup)
	r.POST("/api/v1/workgroups/{id}/checkins", s.idempotent(s.checkIn))
	r.POST("/api/v1/workgroups/{id}/finish", s.idempotent(s.finishWorkGroup))
	r.POST("/api/v1/defects", s.idempotent(s.createDefect))
	r.GET("/api/v1/defects", s.listDefects)
	r.GET("/api/v1/defects/{id}", s.getDefect)
	r.POST("/api/v1/defects/{id}/start", s.idempotent(s.startDefect))
	r.POST("/api/v1/defects/{id}/close", s.idempotent(s.closeDefect))
	r.POST("/api/v1/retests", s.idempotent(s.submitRetest))
	r.GET("/api/v1/retests", s.listRetests)
	r.POST("/api/v1/retests/{id}/accept", s.idempotent(s.acceptRetest))

	// 送电与开通
	r.POST("/api/v1/power-requests", s.idempotent(s.applyPowerRequest))
	r.GET("/api/v1/power-requests", s.listPowerRequests)
	r.POST("/api/v1/power-requests/{id}/approve", s.idempotent(s.approvePowerRequest))
	r.POST("/api/v1/power-requests/{id}/reject", s.idempotent(s.rejectPowerRequest))
	r.GET("/api/v1/permits", s.listPermits)
	r.GET("/api/v1/permits/{id}", s.getPermit)
	r.POST("/api/v1/permits/{id}/revoke", s.idempotent(s.revokePermit))

	// 风险查询
	r.GET("/api/v1/queries/unopened-sections", s.queryUnopenedSections)
	r.GET("/api/v1/queries/zone-conflicts", s.queryZoneConflicts)
	r.GET("/api/v1/queries/defect-trends", s.queryDefectTrends)
	r.GET("/api/v1/queries/grounding-expiring", s.queryGroundingExpiring)
	r.GET("/api/v1/queries/permit-gaps", s.queryPermitGaps)

	// 运维
	r.GET("/api/v1/audits", s.listAudits)
	r.GET("/api/v1/notifications", s.listNotifications)
	r.GET("/api/v1/jobs", s.listJobs)
}

// healthz 健康检查，含数据库探活。
func (s *Server) healthz(w http.ResponseWriter, r *http.Request) error {
	if err := s.db.Ping(context.Background()); err != nil {
		return httpx.Internal(err)
	}
	httpx.WriteJSON(w, http.StatusOK, map[string]any{"status": "ok"})
	return nil
}
