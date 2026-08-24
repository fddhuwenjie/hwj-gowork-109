package httpapi

import (
	"net/http"

	"hwj-gowork-109/internal/domain"
	"hwj-gowork-109/internal/httpx"
	"hwj-gowork-109/internal/sqlite"
)

type confirmGroundingReq struct {
	BlockadeID int64    `json:"blockade_id"`
	SectionIDs []int64  `json:"section_ids"`
	Points     []string `json:"points"`
	Verifier   string   `json:"verifier"`
}

func (s *Server) confirmGrounding(w http.ResponseWriter, r *http.Request) error {
	var req confirmGroundingReq
	if err := decodeBody(r, &req); err != nil {
		return err
	}
	g, err := s.svc.ConfirmGrounding(r.Context(), req.BlockadeID, req.SectionIDs, req.Points, req.Verifier)
	if err != nil {
		return err
	}
	httpx.WriteJSON(w, http.StatusCreated, g)
	return nil
}

func (s *Server) listGroundings(w http.ResponseWriter, r *http.Request) error {
	page, err := httpx.ParsePage(r)
	if err != nil {
		return err
	}
	items, err := s.svc.ListGroundings(r.Context(), sqlite.GroundingFilter{
		Status: httpx.QueryString(r, "status"),
	}, page.Cursor, page.Limit)
	if err != nil {
		return err
	}
	httpx.WriteJSON(w, http.StatusOK, httpx.NewListResult(items, page.Limit, func(x domain.Grounding) int64 { return x.ID }))
	return nil
}

type extendGroundingReq struct {
	Actor      string `json:"actor"`
	Version    int64  `json:"version"`
	ValidUntil int64  `json:"valid_until"`
}

func (s *Server) extendGrounding(w http.ResponseWriter, r *http.Request) error {
	id, ok := httpx.PathParamID(r, "id")
	if !ok {
		return httpx.Validation("id 非法")
	}
	var req extendGroundingReq
	if err := decodeBody(r, &req); err != nil {
		return err
	}
	if err := s.svc.ExtendGrounding(r.Context(), id, req.Version, req.ValidUntil, req.Actor); err != nil {
		return err
	}
	httpx.WriteJSON(w, http.StatusOK, map[string]any{"ok": true})
	return nil
}

type removeGroundingReq struct {
	Actor   string `json:"actor"`
	Version int64  `json:"version"`
}

func (s *Server) removeGrounding(w http.ResponseWriter, r *http.Request) error {
	id, ok := httpx.PathParamID(r, "id")
	if !ok {
		return httpx.Validation("id 非法")
	}
	var req removeGroundingReq
	if err := decodeBody(r, &req); err != nil {
		return err
	}
	permit, err := s.svc.RemoveGrounding(r.Context(), id, req.Version, req.Actor)
	if err != nil {
		return err
	}
	httpx.WriteJSON(w, http.StatusOK, permit)
	return nil
}

type createWorkGroupReq struct {
	WindowID int64    `json:"window_id"`
	Name     string   `json:"name"`
	Leader   string   `json:"leader"`
	Members  []string `json:"members"`
}

func (s *Server) createWorkGroup(w http.ResponseWriter, r *http.Request) error {
	var req createWorkGroupReq
	if err := decodeBody(r, &req); err != nil {
		return err
	}
	g, err := s.svc.CreateWorkGroup(r.Context(), req.WindowID, req.Name, req.Leader, req.Members)
	if err != nil {
		return err
	}
	httpx.WriteJSON(w, http.StatusCreated, g)
	return nil
}

func (s *Server) listWorkGroups(w http.ResponseWriter, r *http.Request) error {
	page, err := httpx.ParsePage(r)
	if err != nil {
		return err
	}
	windowID, err := httpx.QueryInt64(r, "window_id")
	if err != nil {
		return err
	}
	items, err := s.svc.ListWorkGroups(r.Context(), sqlite.WorkGroupFilter{
		WindowID: windowID, Status: httpx.QueryString(r, "status"),
	}, page.Cursor, page.Limit)
	if err != nil {
		return err
	}
	httpx.WriteJSON(w, http.StatusOK, httpx.NewListResult(items, page.Limit, func(x domain.WorkGroup) int64 { return x.ID }))
	return nil
}

func (s *Server) getWorkGroup(w http.ResponseWriter, r *http.Request) error {
	id, ok := httpx.PathParamID(r, "id")
	if !ok {
		return httpx.Validation("id 非法")
	}
	g, err := s.svc.GetWorkGroup(r.Context(), id)
	if err != nil {
		return err
	}
	checkins, err := s.svc.ListCheckIns(r.Context(), id)
	if err != nil {
		return err
	}
	httpx.WriteJSON(w, http.StatusOK, map[string]any{"workgroup": g, "checkins": checkins})
	return nil
}

type checkInReq struct {
	Member string `json:"member"`
}

func (s *Server) checkIn(w http.ResponseWriter, r *http.Request) error {
	id, ok := httpx.PathParamID(r, "id")
	if !ok {
		return httpx.Validation("id 非法")
	}
	var req checkInReq
	if err := decodeBody(r, &req); err != nil {
		return err
	}
	ci, created, err := s.svc.CheckIn(r.Context(), id, req.Member)
	if err != nil {
		return err
	}
	httpx.WriteJSON(w, http.StatusOK, map[string]any{"checkin": ci, "created": created})
	return nil
}

func (s *Server) finishWorkGroup(w http.ResponseWriter, r *http.Request) error {
	id, ok := httpx.PathParamID(r, "id")
	if !ok {
		return httpx.Validation("id 非法")
	}
	var req actorReq
	if err := decodeBody(r, &req); err != nil {
		return err
	}
	if err := s.svc.FinishWorkGroup(r.Context(), id, req.Version, req.Actor); err != nil {
		return err
	}
	httpx.WriteJSON(w, http.StatusOK, map[string]any{"ok": true})
	return nil
}
