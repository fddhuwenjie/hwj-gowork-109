package httpapi

import (
	"net/http"

	"hwj-gowork-109/internal/domain"
	"hwj-gowork-109/internal/httpx"
	"hwj-gowork-109/internal/sqlite"
)

type createLineReq struct {
	Code string `json:"code"`
	Name string `json:"name"`
}

func (s *Server) createLine(w http.ResponseWriter, r *http.Request) error {
	var req createLineReq
	if err := decodeBody(r, &req); err != nil {
		return err
	}
	line, err := s.svc.CreateLine(r.Context(), req.Code, req.Name)
	if err != nil {
		return err
	}
	httpx.WriteJSON(w, http.StatusCreated, line)
	return nil
}

func (s *Server) listLines(w http.ResponseWriter, r *http.Request) error {
	page, err := httpx.ParsePage(r)
	if err != nil {
		return err
	}
	items, err := s.svc.ListLines(r.Context(), sqlite.LineFilter{
		Status: httpx.QueryString(r, "status"),
	}, page.Cursor, page.Limit)
	if err != nil {
		return err
	}
	httpx.WriteJSON(w, http.StatusOK, httpx.NewListResult(items, page.Limit, func(l domain.Line) int64 { return l.ID }))
	return nil
}

func (s *Server) getLine(w http.ResponseWriter, r *http.Request) error {
	id, ok := httpx.PathParamID(r, "id")
	if !ok {
		return httpx.Validation("id 非法")
	}
	line, err := s.svc.GetLine(r.Context(), id)
	if err != nil {
		return err
	}
	httpx.WriteJSON(w, http.StatusOK, line)
	return nil
}

type adjacencyReq struct {
	AdjacentLineID int64  `json:"adjacent_line_id"`
	Actor          string `json:"actor"`
}

func (s *Server) addAdjacency(w http.ResponseWriter, r *http.Request) error {
	id, ok := httpx.PathParamID(r, "id")
	if !ok {
		return httpx.Validation("id 非法")
	}
	var req adjacencyReq
	if err := decodeBody(r, &req); err != nil {
		return err
	}
	if req.AdjacentLineID <= 0 {
		return httpx.Validation("adjacent_line_id 非法")
	}
	if err := s.svc.AddAdjacency(r.Context(), id, req.AdjacentLineID, req.Actor); err != nil {
		return err
	}
	httpx.WriteJSON(w, http.StatusOK, map[string]any{"ok": true})
	return nil
}

type createSectionReq struct {
	LineID  int64   `json:"line_id"`
	Code    string  `json:"code"`
	Name    string  `json:"name"`
	StartKM float64 `json:"start_km"`
	EndKM   float64 `json:"end_km"`
}

func (s *Server) createSection(w http.ResponseWriter, r *http.Request) error {
	var req createSectionReq
	if err := decodeBody(r, &req); err != nil {
		return err
	}
	sec, err := s.svc.CreateSection(r.Context(), req.LineID, req.Code, req.Name, req.StartKM, req.EndKM)
	if err != nil {
		return err
	}
	httpx.WriteJSON(w, http.StatusCreated, sec)
	return nil
}

func (s *Server) listSections(w http.ResponseWriter, r *http.Request) error {
	page, err := httpx.ParsePage(r)
	if err != nil {
		return err
	}
	lineID, err := httpx.QueryInt64(r, "line_id")
	if err != nil {
		return err
	}
	items, err := s.svc.ListSections(r.Context(), sqlite.SectionFilter{
		LineID: lineID, Status: httpx.QueryString(r, "status"),
	}, page.Cursor, page.Limit)
	if err != nil {
		return err
	}
	httpx.WriteJSON(w, http.StatusOK, httpx.NewListResult(items, page.Limit, func(x domain.Section) int64 { return x.ID }))
	return nil
}

type createZoneReq struct {
	LineID int64  `json:"line_id"`
	Code   string `json:"code"`
	Name   string `json:"name"`
}

func (s *Server) createZone(w http.ResponseWriter, r *http.Request) error {
	var req createZoneReq
	if err := decodeBody(r, &req); err != nil {
		return err
	}
	zone, err := s.svc.CreateZone(r.Context(), req.LineID, req.Code, req.Name)
	if err != nil {
		return err
	}
	httpx.WriteJSON(w, http.StatusCreated, zone)
	return nil
}

func (s *Server) listZones(w http.ResponseWriter, r *http.Request) error {
	page, err := httpx.ParsePage(r)
	if err != nil {
		return err
	}
	lineID, err := httpx.QueryInt64(r, "line_id")
	if err != nil {
		return err
	}
	items, err := s.svc.ListZones(r.Context(), sqlite.ZoneFilter{
		LineID: lineID, Status: httpx.QueryString(r, "status"),
	}, page.Cursor, page.Limit)
	if err != nil {
		return err
	}
	httpx.WriteJSON(w, http.StatusOK, httpx.NewListResult(items, page.Limit, func(x domain.PowerZone) int64 { return x.ID }))
	return nil
}

type bindZoneSectionReq struct {
	SectionID int64  `json:"section_id"`
	Actor     string `json:"actor"`
}

func (s *Server) bindZoneSection(w http.ResponseWriter, r *http.Request) error {
	id, ok := httpx.PathParamID(r, "id")
	if !ok {
		return httpx.Validation("id 非法")
	}
	var req bindZoneSectionReq
	if err := decodeBody(r, &req); err != nil {
		return err
	}
	if req.SectionID <= 0 {
		return httpx.Validation("section_id 非法")
	}
	if err := s.svc.BindZoneSection(r.Context(), id, req.SectionID, req.Actor); err != nil {
		return err
	}
	httpx.WriteJSON(w, http.StatusOK, map[string]any{"ok": true})
	return nil
}

func (s *Server) listZoneSections(w http.ResponseWriter, r *http.Request) error {
	id, ok := httpx.PathParamID(r, "id")
	if !ok {
		return httpx.Validation("id 非法")
	}
	ids, err := s.svc.ZoneSectionIDs(r.Context(), id)
	if err != nil {
		return err
	}
	httpx.WriteJSON(w, http.StatusOK, map[string]any{"section_ids": ids})
	return nil
}

type createDeviceReq struct {
	ZoneID    int64  `json:"zone_id"`
	SectionID int64  `json:"section_id"`
	Kind      string `json:"kind"`
	Code      string `json:"code"`
	Name      string `json:"name"`
}

func (s *Server) createDevice(w http.ResponseWriter, r *http.Request) error {
	var req createDeviceReq
	if err := decodeBody(r, &req); err != nil {
		return err
	}
	dev, err := s.svc.CreateDevice(r.Context(), req.ZoneID, req.SectionID, req.Kind, req.Code, req.Name)
	if err != nil {
		return err
	}
	httpx.WriteJSON(w, http.StatusCreated, dev)
	return nil
}

func (s *Server) listDevices(w http.ResponseWriter, r *http.Request) error {
	page, err := httpx.ParsePage(r)
	if err != nil {
		return err
	}
	zoneID, err := httpx.QueryInt64(r, "zone_id")
	if err != nil {
		return err
	}
	items, err := s.svc.ListDevices(r.Context(), sqlite.DeviceFilter{
		ZoneID: zoneID, Status: httpx.QueryString(r, "status"),
	}, page.Cursor, page.Limit)
	if err != nil {
		return err
	}
	httpx.WriteJSON(w, http.StatusOK, httpx.NewListResult(items, page.Limit, func(x domain.Device) int64 { return x.ID }))
	return nil
}

type disableDeviceReq struct {
	Reason  string `json:"reason"`
	Actor   string `json:"actor"`
	Version int64  `json:"version"`
}

func (s *Server) disableDevice(w http.ResponseWriter, r *http.Request) error {
	id, ok := httpx.PathParamID(r, "id")
	if !ok {
		return httpx.Validation("id 非法")
	}
	var req disableDeviceReq
	if err := decodeBody(r, &req); err != nil {
		return err
	}
	if err := s.svc.DisableDevice(r.Context(), id, req.Version, req.Reason, req.Actor); err != nil {
		return err
	}
	httpx.WriteJSON(w, http.StatusOK, map[string]any{"ok": true})
	return nil
}
