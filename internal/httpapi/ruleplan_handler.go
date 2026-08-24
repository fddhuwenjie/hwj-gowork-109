package httpapi

import (
	"net/http"

	"hwj-gowork-109/internal/domain"
	"hwj-gowork-109/internal/httpx"
	"hwj-gowork-109/internal/sqlite"
)

type createRuleVersionReq struct {
	LineID    int64              `json:"line_id"`
	VersionNo string             `json:"version_no"`
	Content   domain.RuleContent `json:"content"`
}

func (s *Server) createRuleVersion(w http.ResponseWriter, r *http.Request) error {
	var req createRuleVersionReq
	if err := decodeBody(r, &req); err != nil {
		return err
	}
	rv, err := s.svc.CreateRuleVersion(r.Context(), req.LineID, req.VersionNo, req.Content)
	if err != nil {
		return err
	}
	httpx.WriteJSON(w, http.StatusCreated, rv)
	return nil
}

type actorReq struct {
	Actor   string `json:"actor"`
	Version int64  `json:"version"`
}

func (s *Server) activateRuleVersion(w http.ResponseWriter, r *http.Request) error {
	id, ok := httpx.PathParamID(r, "id")
	if !ok {
		return httpx.Validation("id 非法")
	}
	var req actorReq
	if err := decodeBody(r, &req); err != nil {
		return err
	}
	if err := s.svc.ActivateRuleVersion(r.Context(), id, req.Actor); err != nil {
		return err
	}
	httpx.WriteJSON(w, http.StatusOK, map[string]any{"ok": true})
	return nil
}

func (s *Server) listRuleVersions(w http.ResponseWriter, r *http.Request) error {
	page, err := httpx.ParsePage(r)
	if err != nil {
		return err
	}
	lineID, err := httpx.QueryInt64(r, "line_id")
	if err != nil {
		return err
	}
	items, err := s.svc.ListRuleVersions(r.Context(), sqlite.RuleFilter{
		LineID: lineID, Status: httpx.QueryString(r, "status"),
	}, page.Cursor, page.Limit)
	if err != nil {
		return err
	}
	httpx.WriteJSON(w, http.StatusOK, httpx.NewListResult(items, page.Limit, func(x domain.RuleVersion) int64 { return x.ID }))
	return nil
}

type createPlanReq struct {
	LineID      int64   `json:"line_id"`
	Title       string  `json:"title"`
	Description string  `json:"description"`
	ZoneIDs     []int64 `json:"zone_ids"`
	SectionIDs  []int64 `json:"section_ids"`
}

func (s *Server) createPlan(w http.ResponseWriter, r *http.Request) error {
	var req createPlanReq
	if err := decodeBody(r, &req); err != nil {
		return err
	}
	plan, err := s.svc.CreatePlan(r.Context(), req.LineID, req.Title, req.Description, req.ZoneIDs, req.SectionIDs)
	if err != nil {
		return err
	}
	httpx.WriteJSON(w, http.StatusCreated, plan)
	return nil
}

func (s *Server) listPlans(w http.ResponseWriter, r *http.Request) error {
	page, err := httpx.ParsePage(r)
	if err != nil {
		return err
	}
	lineID, err := httpx.QueryInt64(r, "line_id")
	if err != nil {
		return err
	}
	items, err := s.svc.ListPlans(r.Context(), sqlite.PlanFilter{
		LineID: lineID, Status: httpx.QueryString(r, "status"),
	}, page.Cursor, page.Limit)
	if err != nil {
		return err
	}
	httpx.WriteJSON(w, http.StatusOK, httpx.NewListResult(items, page.Limit, func(x domain.Plan) int64 { return x.ID }))
	return nil
}

func (s *Server) getPlan(w http.ResponseWriter, r *http.Request) error {
	id, ok := httpx.PathParamID(r, "id")
	if !ok {
		return httpx.Validation("id 非法")
	}
	plan, err := s.svc.GetPlan(r.Context(), id)
	if err != nil {
		return err
	}
	httpx.WriteJSON(w, http.StatusOK, plan)
	return nil
}

func (s *Server) approvePlan(w http.ResponseWriter, r *http.Request) error {
	id, ok := httpx.PathParamID(r, "id")
	if !ok {
		return httpx.Validation("id 非法")
	}
	var req actorReq
	if err := decodeBody(r, &req); err != nil {
		return err
	}
	plan, err := s.svc.ApprovePlan(r.Context(), id, req.Version, req.Actor)
	if err != nil {
		return err
	}
	httpx.WriteJSON(w, http.StatusOK, plan)
	return nil
}

func (s *Server) cancelPlan(w http.ResponseWriter, r *http.Request) error {
	id, ok := httpx.PathParamID(r, "id")
	if !ok {
		return httpx.Validation("id 非法")
	}
	var req actorReq
	if err := decodeBody(r, &req); err != nil {
		return err
	}
	if err := s.svc.CancelPlan(r.Context(), id, req.Version, req.Actor); err != nil {
		return err
	}
	httpx.WriteJSON(w, http.StatusOK, map[string]any{"ok": true})
	return nil
}
