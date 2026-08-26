package handler

import (
	"net/http"

	"inspection/internal/model"
	"inspection/pkg/httpx"
)

func (s *Server) registerInspectionPointRoutes(mux *http.ServeMux) {
	mux.HandleFunc("POST /api/inspection-points", s.createInspectionPoint)
	mux.HandleFunc("GET /api/inspection-points", s.listInspectionPoints)
	mux.HandleFunc("GET /api/inspection-points/{id}", s.getInspectionPoint)
	mux.HandleFunc("PUT /api/inspection-points/{id}", s.updateInspectionPoint)
	mux.HandleFunc("DELETE /api/inspection-points/{id}", s.deleteInspectionPoint)
}

type createInspectionPointRequest struct {
	Name        string `json:"name"`
	Location    string `json:"location"`
	EquipmentID string `json:"equipment_id"`
	Method      string `json:"method"`
	Frequency   string `json:"frequency"`
}

func (s *Server) createInspectionPoint(w http.ResponseWriter, r *http.Request) {
	var req createInspectionPointRequest
	if err := httpx.Decode(r, &req); err != nil {
		httpx.BadRequest(w, "请求体解析失败: "+err.Error())
		return
	}
	p, err := s.svc.CreateInspectionPoint(model.InspectionPoint{
		Name: req.Name, Location: req.Location, EquipmentID: req.EquipmentID,
		Method: req.Method, Frequency: req.Frequency,
	})
	if err != nil {
		writeServiceError(w, err)
		return
	}
	httpx.Created(w, p)
}

func (s *Server) listInspectionPoints(w http.ResponseWriter, r *http.Request) {
	pp := httpx.ParsePagination(r, 20, s.maxPageSize())
	filter := model.InspectionPointFilter{EquipmentID: r.URL.Query().Get("equipment_id")}
	items, total, err := s.svc.ListInspectionPoints(filter, pp.Page, pp.Size)
	if err != nil {
		writeServiceError(w, err)
		return
	}
	httpx.OK(w, httpx.PageResult{
		Items:      items,
		Pagination: httpx.Pagination{Page: pp.Page, Size: pp.Size, Total: total},
	})
}

func (s *Server) getInspectionPoint(w http.ResponseWriter, r *http.Request) {
	p, err := s.svc.GetInspectionPoint(r.PathValue("id"))
	if err != nil {
		writeServiceError(w, err)
		return
	}
	httpx.OK(w, p)
}

func (s *Server) updateInspectionPoint(w http.ResponseWriter, r *http.Request) {
	var req createInspectionPointRequest
	if err := httpx.Decode(r, &req); err != nil {
		httpx.BadRequest(w, "请求体解析失败: "+err.Error())
		return
	}
	p, err := s.svc.UpdateInspectionPoint(r.PathValue("id"), model.InspectionPoint{
		Name: req.Name, Location: req.Location, EquipmentID: req.EquipmentID,
		Method: req.Method, Frequency: req.Frequency,
	})
	if err != nil {
		writeServiceError(w, err)
		return
	}
	httpx.OK(w, p)
}

func (s *Server) deleteInspectionPoint(w http.ResponseWriter, r *http.Request) {
	if err := s.svc.DeleteInspectionPoint(r.PathValue("id")); err != nil {
		writeServiceError(w, err)
		return
	}
	httpx.NoContent(w)
}
