package handler

import (
	"net/http"

	"inspection/internal/model"
	"inspection/pkg/httpx"
)

func (s *Server) registerEquipmentRoutes(mux *http.ServeMux) {
	mux.HandleFunc("POST /api/equipments", s.createEquipment)
	mux.HandleFunc("GET /api/equipments", s.listEquipments)
	mux.HandleFunc("GET /api/equipments/{id}", s.getEquipment)
	mux.HandleFunc("PUT /api/equipments/{id}", s.updateEquipment)
	mux.HandleFunc("POST /api/equipments/{id}/transition", s.transitionEquipment)
	mux.HandleFunc("DELETE /api/equipments/{id}", s.deleteEquipment)
}

type createEquipmentRequest struct {
	Code         string `json:"code"`
	Name         string `json:"name"`
	Category     string `json:"category"`
	Location     string `json:"location"`
	Manufacturer string `json:"manufacturer"`
	InstallDate  string `json:"install_date"`
}

func (s *Server) createEquipment(w http.ResponseWriter, r *http.Request) {
	var req createEquipmentRequest
	if err := httpx.Decode(r, &req); err != nil {
		httpx.BadRequest(w, "请求体解析失败: "+err.Error())
		return
	}
	e, err := s.svc.CreateEquipment(model.Equipment{
		Code: req.Code, Name: req.Name, Category: req.Category, Location: req.Location,
		Manufacturer: req.Manufacturer, InstallDate: req.InstallDate,
	})
	if err != nil {
		writeServiceError(w, err)
		return
	}
	httpx.Created(w, e)
}

func (s *Server) listEquipments(w http.ResponseWriter, r *http.Request) {
	pp := httpx.ParsePagination(r, 20, s.maxPageSize())
	filter := model.EquipmentFilter{
		Category: r.URL.Query().Get("category"),
		Status:   r.URL.Query().Get("status"),
		Keyword:  r.URL.Query().Get("keyword"),
	}
	items, total, err := s.svc.ListEquipments(filter, pp.Page, pp.Size)
	if err != nil {
		writeServiceError(w, err)
		return
	}
	httpx.OK(w, httpx.PageResult{
		Items:      items,
		Pagination: httpx.Pagination{Page: pp.Page, Size: pp.Size, Total: total},
	})
}

func (s *Server) getEquipment(w http.ResponseWriter, r *http.Request) {
	e, err := s.svc.GetEquipment(r.PathValue("id"))
	if err != nil {
		writeServiceError(w, err)
		return
	}
	httpx.OK(w, e)
}

func (s *Server) updateEquipment(w http.ResponseWriter, r *http.Request) {
	var req createEquipmentRequest
	if err := httpx.Decode(r, &req); err != nil {
		httpx.BadRequest(w, "请求体解析失败: "+err.Error())
		return
	}
	e, err := s.svc.UpdateEquipment(r.PathValue("id"), model.Equipment{
		Code: req.Code, Name: req.Name, Category: req.Category, Location: req.Location,
		Manufacturer: req.Manufacturer, InstallDate: req.InstallDate,
	})
	if err != nil {
		writeServiceError(w, err)
		return
	}
	httpx.OK(w, e)
}

type transitionEquipmentRequest struct {
	Status string `json:"status"`
}

func (s *Server) transitionEquipment(w http.ResponseWriter, r *http.Request) {
	var req transitionEquipmentRequest
	if err := httpx.Decode(r, &req); err != nil {
		httpx.BadRequest(w, "请求体解析失败: "+err.Error())
		return
	}
	e, err := s.svc.TransitionEquipment(r.PathValue("id"), req.Status)
	if err != nil {
		writeServiceError(w, err)
		return
	}
	httpx.OK(w, e)
}

func (s *Server) deleteEquipment(w http.ResponseWriter, r *http.Request) {
	if err := s.svc.DeleteEquipment(r.PathValue("id")); err != nil {
		writeServiceError(w, err)
		return
	}
	httpx.NoContent(w)
}
