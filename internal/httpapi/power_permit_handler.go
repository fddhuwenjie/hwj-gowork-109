package httpapi

import (
	"net/http"

	"hwj-gowork-109/internal/domain"
	"hwj-gowork-109/internal/httpx"
	"hwj-gowork-109/internal/sqlite"
)

type applyPowerReq struct {
	WindowID  int64  `json:"window_id"`
	AppliedBy string `json:"applied_by"`
}

func (s *Server) applyPowerRequest(w http.ResponseWriter, r *http.Request) error {
	var req applyPowerReq
	if err := decodeBody(r, &req); err != nil {
		return err
	}
	p, err := s.svc.ApplyPowerRequest(r.Context(), req.WindowID, req.AppliedBy)
	if err != nil {
		return err
	}
	httpx.WriteJSON(w, http.StatusCreated, p)
	return nil
}

func (s *Server) listPowerRequests(w http.ResponseWriter, r *http.Request) error {
	page, err := httpx.ParsePage(r)
	if err != nil {
		return err
	}
	items, err := s.svc.ListPowerRequests(r.Context(), sqlite.PowerRequestFilter{
		Status: httpx.QueryString(r, "status"),
	}, page.Cursor, page.Limit)
	if err != nil {
		return err
	}
	httpx.WriteJSON(w, http.StatusOK, httpx.NewListResult(items, page.Limit, func(x domain.PowerRequest) int64 { return x.ID }))
	return nil
}

type reviewPowerReq struct {
	Reviewer string `json:"reviewer"`
	Version  int64  `json:"version"`
	Reason   string `json:"reason"`
}

func (s *Server) approvePowerRequest(w http.ResponseWriter, r *http.Request) error {
	id, ok := httpx.PathParamID(r, "id")
	if !ok {
		return httpx.Validation("id 非法")
	}
	var req reviewPowerReq
	if err := decodeBody(r, &req); err != nil {
		return err
	}
	if err := s.svc.ApprovePowerRequest(r.Context(), id, req.Version, req.Reviewer); err != nil {
		return err
	}
	httpx.WriteJSON(w, http.StatusOK, map[string]any{"ok": true})
	return nil
}

func (s *Server) rejectPowerRequest(w http.ResponseWriter, r *http.Request) error {
	id, ok := httpx.PathParamID(r, "id")
	if !ok {
		return httpx.Validation("id 非法")
	}
	var req reviewPowerReq
	if err := decodeBody(r, &req); err != nil {
		return err
	}
	if err := s.svc.RejectPowerRequest(r.Context(), id, req.Version, req.Reviewer, req.Reason); err != nil {
		return err
	}
	httpx.WriteJSON(w, http.StatusOK, map[string]any{"ok": true})
	return nil
}

func (s *Server) listPermits(w http.ResponseWriter, r *http.Request) error {
	page, err := httpx.ParsePage(r)
	if err != nil {
		return err
	}
	windowID, err := httpx.QueryInt64(r, "window_id")
	if err != nil {
		return err
	}
	items, err := s.svc.ListPermits(r.Context(), sqlite.PermitFilter{
		WindowID: windowID, Status: httpx.QueryString(r, "status"),
	}, page.Cursor, page.Limit)
	if err != nil {
		return err
	}
	httpx.WriteJSON(w, http.StatusOK, httpx.NewListResult(items, page.Limit, func(x domain.Permit) int64 { return x.ID }))
	return nil
}

func (s *Server) getPermit(w http.ResponseWriter, r *http.Request) error {
	id, ok := httpx.PathParamID(r, "id")
	if !ok {
		return httpx.Validation("id 非法")
	}
	p, err := s.svc.GetPermit(r.Context(), id)
	if err != nil {
		return err
	}
	httpx.WriteJSON(w, http.StatusOK, p)
	return nil
}

type revokePermitReq struct {
	Actor   string `json:"actor"`
	Version int64  `json:"version"`
	Reason  string `json:"reason"`
}

func (s *Server) revokePermit(w http.ResponseWriter, r *http.Request) error {
	id, ok := httpx.PathParamID(r, "id")
	if !ok {
		return httpx.Validation("id 非法")
	}
	var req revokePermitReq
	if err := decodeBody(r, &req); err != nil {
		return err
	}
	if err := s.svc.RevokePermit(r.Context(), id, req.Version, req.Actor, req.Reason); err != nil {
		return err
	}
	httpx.WriteJSON(w, http.StatusOK, map[string]any{"ok": true})
	return nil
}
