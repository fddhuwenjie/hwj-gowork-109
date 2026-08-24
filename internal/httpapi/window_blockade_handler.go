package httpapi

import (
	"net/http"

	"hwj-gowork-109/internal/domain"
	"hwj-gowork-109/internal/httpx"
	"hwj-gowork-109/internal/sqlite"
)

type applyWindowReq struct {
	PlanID  int64 `json:"plan_id"`
	ZoneID  int64 `json:"zone_id"`
	StartAt int64 `json:"start_at"`
	EndAt   int64 `json:"end_at"`
}

func (s *Server) applyWindow(w http.ResponseWriter, r *http.Request) error {
	var req applyWindowReq
	if err := decodeBody(r, &req); err != nil {
		return err
	}
	win, err := s.svc.ApplyWindow(r.Context(), req.PlanID, req.ZoneID, req.StartAt, req.EndAt)
	if err != nil {
		return err
	}
	httpx.WriteJSON(w, http.StatusCreated, win)
	return nil
}

func (s *Server) listWindows(w http.ResponseWriter, r *http.Request) error {
	page, err := httpx.ParsePage(r)
	if err != nil {
		return err
	}
	zoneID, err := httpx.QueryInt64(r, "zone_id")
	if err != nil {
		return err
	}
	planID, err := httpx.QueryInt64(r, "plan_id")
	if err != nil {
		return err
	}
	items, err := s.svc.ListWindows(r.Context(), sqlite.WindowFilter{
		ZoneID: zoneID, PlanID: planID, Status: httpx.QueryString(r, "status"),
	}, page.Cursor, page.Limit)
	if err != nil {
		return err
	}
	httpx.WriteJSON(w, http.StatusOK, httpx.NewListResult(items, page.Limit, func(x domain.Window) int64 { return x.ID }))
	return nil
}

func (s *Server) getWindow(w http.ResponseWriter, r *http.Request) error {
	id, ok := httpx.PathParamID(r, "id")
	if !ok {
		return httpx.Validation("id 非法")
	}
	win, err := s.svc.GetWindow(r.Context(), id)
	if err != nil {
		return err
	}
	httpx.WriteJSON(w, http.StatusOK, win)
	return nil
}

type grantWindowReq struct {
	Actor           string `json:"actor"`
	Version         int64  `json:"version"`
	ImpactConfirmed bool   `json:"impact_confirmed"`
	ImpactNote      string `json:"impact_note"`
}

func (s *Server) grantWindow(w http.ResponseWriter, r *http.Request) error {
	id, ok := httpx.PathParamID(r, "id")
	if !ok {
		return httpx.Validation("id 非法")
	}
	var req grantWindowReq
	if err := decodeBody(r, &req); err != nil {
		return err
	}
	win, err := s.svc.GrantWindow(r.Context(), id, req.Version, req.Actor, req.ImpactConfirmed, req.ImpactNote)
	if err != nil {
		return err
	}
	httpx.WriteJSON(w, http.StatusOK, win)
	return nil
}

type rejectWindowReq struct {
	Actor   string `json:"actor"`
	Version int64  `json:"version"`
	Reason  string `json:"reason"`
}

func (s *Server) rejectWindow(w http.ResponseWriter, r *http.Request) error {
	id, ok := httpx.PathParamID(r, "id")
	if !ok {
		return httpx.Validation("id 非法")
	}
	var req rejectWindowReq
	if err := decodeBody(r, &req); err != nil {
		return err
	}
	if err := s.svc.RejectWindow(r.Context(), id, req.Version, req.Actor, req.Reason); err != nil {
		return err
	}
	httpx.WriteJSON(w, http.StatusOK, map[string]any{"ok": true})
	return nil
}

func (s *Server) cancelWindow(w http.ResponseWriter, r *http.Request) error {
	id, ok := httpx.PathParamID(r, "id")
	if !ok {
		return httpx.Validation("id 非法")
	}
	var req actorReq
	if err := decodeBody(r, &req); err != nil {
		return err
	}
	if err := s.svc.CancelWindow(r.Context(), id, req.Version, req.Actor); err != nil {
		return err
	}
	httpx.WriteJSON(w, http.StatusOK, map[string]any{"ok": true})
	return nil
}

type issueBlockadeReq struct {
	WindowID   int64   `json:"window_id"`
	CommandNo  string  `json:"command_no"`
	IssuedBy   string  `json:"issued_by"`
	SectionIDs []int64 `json:"section_ids"`
}

func (s *Server) issueBlockade(w http.ResponseWriter, r *http.Request) error {
	var req issueBlockadeReq
	if err := decodeBody(r, &req); err != nil {
		return err
	}
	b, err := s.svc.IssueBlockade(r.Context(), req.WindowID, req.CommandNo, req.IssuedBy, req.SectionIDs)
	if err != nil {
		return err
	}
	httpx.WriteJSON(w, http.StatusCreated, b)
	return nil
}

func (s *Server) listBlockades(w http.ResponseWriter, r *http.Request) error {
	page, err := httpx.ParsePage(r)
	if err != nil {
		return err
	}
	windowID, err := httpx.QueryInt64(r, "window_id")
	if err != nil {
		return err
	}
	zoneID, err := httpx.QueryInt64(r, "zone_id")
	if err != nil {
		return err
	}
	items, err := s.svc.ListBlockades(r.Context(), sqlite.BlockadeFilter{
		WindowID: windowID, ZoneID: zoneID, Status: httpx.QueryString(r, "status"),
	}, page.Cursor, page.Limit)
	if err != nil {
		return err
	}
	httpx.WriteJSON(w, http.StatusOK, httpx.NewListResult(items, page.Limit, func(x domain.Blockade) int64 { return x.ID }))
	return nil
}

func (s *Server) getBlockade(w http.ResponseWriter, r *http.Request) error {
	id, ok := httpx.PathParamID(r, "id")
	if !ok {
		return httpx.Validation("id 非法")
	}
	b, err := s.svc.GetBlockade(r.Context(), id)
	if err != nil {
		return err
	}
	httpx.WriteJSON(w, http.StatusOK, b)
	return nil
}

func (s *Server) liftBlockade(w http.ResponseWriter, r *http.Request) error {
	id, ok := httpx.PathParamID(r, "id")
	if !ok {
		return httpx.Validation("id 非法")
	}
	var req actorReq
	if err := decodeBody(r, &req); err != nil {
		return err
	}
	if err := s.svc.LiftBlockade(r.Context(), id, req.Version, req.Actor); err != nil {
		return err
	}
	httpx.WriteJSON(w, http.StatusOK, map[string]any{"ok": true})
	return nil
}
