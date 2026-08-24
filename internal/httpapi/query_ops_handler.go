package httpapi

import (
	"net/http"

	"hwj-gowork-109/internal/domain"
	"hwj-gowork-109/internal/httpx"
	"hwj-gowork-109/internal/sqlite"
)

func (s *Server) queryUnopenedSections(w http.ResponseWriter, r *http.Request) error {
	within, err := httpx.QueryInt64(r, "within_minutes")
	if err != nil {
		return err
	}
	if within <= 0 {
		within = 120
	}
	items, err := s.svc.QueryUnopenedSections(r.Context(), within)
	if err != nil {
		return err
	}
	httpx.WriteJSON(w, http.StatusOK, map[string]any{"items": items})
	return nil
}

func (s *Server) queryZoneConflicts(w http.ResponseWriter, r *http.Request) error {
	items, err := s.svc.QueryZoneConflicts(r.Context())
	if err != nil {
		return err
	}
	httpx.WriteJSON(w, http.StatusOK, map[string]any{"items": items})
	return nil
}

func (s *Server) queryDefectTrends(w http.ResponseWriter, r *http.Request) error {
	days, err := httpx.QueryInt64(r, "days")
	if err != nil {
		return err
	}
	items, err := s.svc.QueryDefectTrends(r.Context(), days)
	if err != nil {
		return err
	}
	httpx.WriteJSON(w, http.StatusOK, map[string]any{"items": items})
	return nil
}

func (s *Server) queryGroundingExpiring(w http.ResponseWriter, r *http.Request) error {
	within, err := httpx.QueryInt64(r, "within_minutes")
	if err != nil {
		return err
	}
	if within <= 0 {
		within = 60
	}
	items, err := s.svc.QueryGroundingExpiring(r.Context(), within)
	if err != nil {
		return err
	}
	httpx.WriteJSON(w, http.StatusOK, map[string]any{"items": items})
	return nil
}

func (s *Server) queryPermitGaps(w http.ResponseWriter, r *http.Request) error {
	windowID, err := httpx.QueryInt64(r, "window_id")
	if err != nil {
		return err
	}
	if windowID <= 0 {
		return httpx.Validation("window_id 不能为空")
	}
	result, err := s.svc.QueryPermitGaps(r.Context(), windowID)
	if err != nil {
		return err
	}
	httpx.WriteJSON(w, http.StatusOK, result)
	return nil
}

func (s *Server) listAudits(w http.ResponseWriter, r *http.Request) error {
	page, err := httpx.ParsePage(r)
	if err != nil {
		return err
	}
	entityID, err := httpx.QueryInt64(r, "entity_id")
	if err != nil {
		return err
	}
	items, err := s.db.Repos().ListAudits(r.Context(), sqlite.AuditFilter{
		Entity: httpx.QueryString(r, "entity"), EntityID: entityID,
	}, page.Cursor, page.Limit)
	if err != nil {
		return httpx.Internal(err)
	}
	httpx.WriteJSON(w, http.StatusOK, httpx.NewListResult(items, page.Limit, func(x domain.Audit) int64 { return x.ID }))
	return nil
}

func (s *Server) listNotifications(w http.ResponseWriter, r *http.Request) error {
	page, err := httpx.ParsePage(r)
	if err != nil {
		return err
	}
	items, err := s.db.Repos().ListNotifications(r.Context(), httpx.QueryString(r, "job_type"), page.Cursor, page.Limit)
	if err != nil {
		return httpx.Internal(err)
	}
	httpx.WriteJSON(w, http.StatusOK, httpx.NewListResult(items, page.Limit, func(x domain.Notification) int64 { return x.ID }))
	return nil
}

func (s *Server) listJobs(w http.ResponseWriter, r *http.Request) error {
	page, err := httpx.ParsePage(r)
	if err != nil {
		return err
	}
	items, err := s.db.Repos().ListJobs(r.Context(), sqlite.JobFilter{
		Status: httpx.QueryString(r, "status"), Type: httpx.QueryString(r, "type"),
	}, page.Cursor, page.Limit)
	if err != nil {
		return httpx.Internal(err)
	}
	httpx.WriteJSON(w, http.StatusOK, httpx.NewListResult(items, page.Limit, func(x domain.Job) int64 { return x.ID }))
	return nil
}
