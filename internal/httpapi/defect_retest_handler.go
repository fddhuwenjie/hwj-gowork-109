package httpapi

import (
	"net/http"

	"hwj-gowork-109/internal/domain"
	"hwj-gowork-109/internal/httpx"
	"hwj-gowork-109/internal/service"
	"hwj-gowork-109/internal/sqlite"
)

type createDefectReq struct {
	WindowID    int64  `json:"window_id"`
	DeviceID    int64  `json:"device_id"`
	SectionID   int64  `json:"section_id"`
	Title       string `json:"title"`
	Level       string `json:"level"`
	Description string `json:"description"`
	FoundBy     string `json:"found_by"`
}

func (s *Server) createDefect(w http.ResponseWriter, r *http.Request) error {
	var req createDefectReq
	if err := decodeBody(r, &req); err != nil {
		return err
	}
	d, err := s.svc.CreateDefect(r.Context(), req.WindowID, req.DeviceID, req.SectionID,
		req.Title, req.Level, req.Description, req.FoundBy)
	if err != nil {
		return err
	}
	httpx.WriteJSON(w, http.StatusCreated, d)
	return nil
}

func (s *Server) listDefects(w http.ResponseWriter, r *http.Request) error {
	page, err := httpx.ParsePage(r)
	if err != nil {
		return err
	}
	windowID, err := httpx.QueryInt64(r, "window_id")
	if err != nil {
		return err
	}
	items, err := s.svc.ListDefects(r.Context(), sqlite.DefectFilter{
		WindowID: windowID,
		Status:   httpx.QueryString(r, "status"),
		Level:    httpx.QueryString(r, "level"),
	}, page.Cursor, page.Limit)
	if err != nil {
		return err
	}
	httpx.WriteJSON(w, http.StatusOK, httpx.NewListResult(items, page.Limit, func(x domain.Defect) int64 { return x.ID }))
	return nil
}

func (s *Server) getDefect(w http.ResponseWriter, r *http.Request) error {
	id, ok := httpx.PathParamID(r, "id")
	if !ok {
		return httpx.Validation("id 非法")
	}
	d, err := s.svc.GetDefect(r.Context(), id)
	if err != nil {
		return err
	}
	httpx.WriteJSON(w, http.StatusOK, d)
	return nil
}

func (s *Server) startDefect(w http.ResponseWriter, r *http.Request) error {
	id, ok := httpx.PathParamID(r, "id")
	if !ok {
		return httpx.Validation("id 非法")
	}
	var req actorReq
	if err := decodeBody(r, &req); err != nil {
		return err
	}
	if err := s.svc.StartDefect(r.Context(), id, req.Version, req.Actor); err != nil {
		return err
	}
	httpx.WriteJSON(w, http.StatusOK, map[string]any{"ok": true})
	return nil
}

type closeDefectReq struct {
	Actor   string              `json:"actor"`
	Version int64               `json:"version"`
	Retest  service.RetestInput `json:"retest"`
}

func (s *Server) closeDefect(w http.ResponseWriter, r *http.Request) error {
	id, ok := httpx.PathParamID(r, "id")
	if !ok {
		return httpx.Validation("id 非法")
	}
	var req closeDefectReq
	if err := decodeBody(r, &req); err != nil {
		return err
	}
	retest, err := s.svc.CloseDefect(r.Context(), id, req.Version, req.Actor, req.Retest)
	if err != nil {
		return err
	}
	httpx.WriteJSON(w, http.StatusOK, retest)
	return nil
}

type submitRetestReq struct {
	DefectID   int64  `json:"defect_id"`
	Result     string `json:"result"`
	Conclusion string `json:"conclusion"`
	TestedBy   string `json:"tested_by"`
	TestedAt   int64  `json:"tested_at"`
}

func (s *Server) submitRetest(w http.ResponseWriter, r *http.Request) error {
	var req submitRetestReq
	if err := decodeBody(r, &req); err != nil {
		return err
	}
	t, err := s.svc.SubmitRetest(r.Context(), req.DefectID, req.Result, req.Conclusion, req.TestedBy, req.TestedAt)
	if err != nil {
		return err
	}
	httpx.WriteJSON(w, http.StatusCreated, t)
	return nil
}

func (s *Server) listRetests(w http.ResponseWriter, r *http.Request) error {
	page, err := httpx.ParsePage(r)
	if err != nil {
		return err
	}
	defectID, err := httpx.QueryInt64(r, "defect_id")
	if err != nil {
		return err
	}
	items, err := s.svc.ListRetests(r.Context(), sqlite.RetestFilter{DefectID: defectID}, page.Cursor, page.Limit)
	if err != nil {
		return err
	}
	httpx.WriteJSON(w, http.StatusOK, httpx.NewListResult(items, page.Limit, func(x domain.Retest) int64 { return x.ID }))
	return nil
}

func (s *Server) acceptRetest(w http.ResponseWriter, r *http.Request) error {
	id, ok := httpx.PathParamID(r, "id")
	if !ok {
		return httpx.Validation("id 非法")
	}
	var req actorReq
	if err := decodeBody(r, &req); err != nil {
		return err
	}
	if err := s.svc.AcceptRetest(r.Context(), id, req.Actor); err != nil {
		return err
	}
	httpx.WriteJSON(w, http.StatusOK, map[string]any{"ok": true})
	return nil
}
