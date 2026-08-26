package handler

import (
	"net/http"

	"inspection/internal/model"
	"inspection/pkg/httpx"
)

func (s *Server) registerDefectRoutes(mux *http.ServeMux) {
	mux.HandleFunc("POST /api/defects", s.createDefect)
	mux.HandleFunc("GET /api/defects", s.listDefects)
	mux.HandleFunc("GET /api/defects/{id}", s.getDefect)
	mux.HandleFunc("PUT /api/defects/{id}", s.updateDefect)
	mux.HandleFunc("POST /api/defects/{id}/repair", s.startRepair)
	mux.HandleFunc("POST /api/defects/{id}/resolve", s.resolveDefect)
	mux.HandleFunc("DELETE /api/defects/{id}", s.deleteDefect)
}

type createDefectRequest struct {
	TaskID      string `json:"task_id"`
	EquipmentID string `json:"equipment_id"`
	Description string `json:"description"`
	Severity    string `json:"severity"`
	Reporter    string `json:"reporter"`
}

func (s *Server) createDefect(w http.ResponseWriter, r *http.Request) {
	var req createDefectRequest
	if err := httpx.Decode(r, &req); err != nil {
		httpx.BadRequest(w, "请求体解析失败: "+err.Error())
		return
	}
	d, err := s.svc.CreateDefect(model.Defect{
		TaskID: req.TaskID, EquipmentID: req.EquipmentID, Description: req.Description,
		Severity: req.Severity, Reporter: req.Reporter,
	})
	if err != nil {
		writeServiceError(w, err)
		return
	}
	httpx.Created(w, d)
}

func (s *Server) listDefects(w http.ResponseWriter, r *http.Request) {
	pp := httpx.ParsePagination(r, 20, s.maxPageSize())
	filter := model.DefectFilter{
		EquipmentID: r.URL.Query().Get("equipment_id"),
		Status:      r.URL.Query().Get("status"),
		Severity:    r.URL.Query().Get("severity"),
	}
	items, total, err := s.svc.ListDefects(filter, pp.Page, pp.Size)
	if err != nil {
		writeServiceError(w, err)
		return
	}
	httpx.OK(w, httpx.PageResult{
		Items:      items,
		Pagination: httpx.Pagination{Page: pp.Page, Size: pp.Size, Total: total},
	})
}

func (s *Server) getDefect(w http.ResponseWriter, r *http.Request) {
	d, err := s.svc.GetDefect(r.PathValue("id"))
	if err != nil {
		writeServiceError(w, err)
		return
	}
	httpx.OK(w, d)
}

type updateDefectRequest struct {
	Description string `json:"description"`
	Severity    string `json:"severity"`
}

func (s *Server) updateDefect(w http.ResponseWriter, r *http.Request) {
	var req updateDefectRequest
	if err := httpx.Decode(r, &req); err != nil {
		httpx.BadRequest(w, "请求体解析失败: "+err.Error())
		return
	}
	d, err := s.svc.UpdateDefect(r.PathValue("id"), model.Defect{Description: req.Description, Severity: req.Severity})
	if err != nil {
		writeServiceError(w, err)
		return
	}
	httpx.OK(w, d)
}

func (s *Server) startRepair(w http.ResponseWriter, r *http.Request) {
	d, err := s.svc.StartRepair(r.PathValue("id"))
	if err != nil {
		writeServiceError(w, err)
		return
	}
	httpx.OK(w, d)
}

func (s *Server) resolveDefect(w http.ResponseWriter, r *http.Request) {
	d, err := s.svc.ResolveDefect(r.PathValue("id"))
	if err != nil {
		writeServiceError(w, err)
		return
	}
	httpx.OK(w, d)
}

func (s *Server) deleteDefect(w http.ResponseWriter, r *http.Request) {
	if err := s.svc.DeleteDefect(r.PathValue("id")); err != nil {
		writeServiceError(w, err)
		return
	}
	httpx.NoContent(w)
}
