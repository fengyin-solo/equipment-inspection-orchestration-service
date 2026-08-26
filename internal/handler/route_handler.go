package handler

import (
	"net/http"

	"inspection/internal/model"
	"inspection/pkg/httpx"
)

func (s *Server) registerRouteRoutes(mux *http.ServeMux) {
	mux.HandleFunc("POST /api/routes", s.createRoute)
	mux.HandleFunc("GET /api/routes", s.listRoutes)
	mux.HandleFunc("GET /api/routes/{id}", s.getRoute)
	mux.HandleFunc("PUT /api/routes/{id}", s.updateRoute)
	mux.HandleFunc("POST /api/routes/{id}/archive", s.archiveRoute)
	mux.HandleFunc("DELETE /api/routes/{id}", s.deleteRoute)
}

type createRouteRequest struct {
	Name        string   `json:"name"`
	Description string   `json:"description"`
	PointIDs    []string `json:"point_ids"`
	Assignee    string   `json:"assignee"`
}

func (s *Server) createRoute(w http.ResponseWriter, r *http.Request) {
	var req createRouteRequest
	if err := httpx.Decode(r, &req); err != nil {
		httpx.BadRequest(w, "请求体解析失败: "+err.Error())
		return
	}
	route, err := s.svc.CreateRoute(model.Route{
		Name: req.Name, Description: req.Description, PointIDs: req.PointIDs, Assignee: req.Assignee,
	})
	if err != nil {
		writeServiceError(w, err)
		return
	}
	httpx.Created(w, route)
}

func (s *Server) listRoutes(w http.ResponseWriter, r *http.Request) {
	pp := httpx.ParsePagination(r, 20, s.maxPageSize())
	filter := model.RouteFilter{
		Status:   r.URL.Query().Get("status"),
		Assignee: r.URL.Query().Get("assignee"),
	}
	items, total, err := s.svc.ListRoutes(filter, pp.Page, pp.Size)
	if err != nil {
		writeServiceError(w, err)
		return
	}
	httpx.OK(w, httpx.PageResult{
		Items:      items,
		Pagination: httpx.Pagination{Page: pp.Page, Size: pp.Size, Total: total},
	})
}

func (s *Server) getRoute(w http.ResponseWriter, r *http.Request) {
	route, err := s.svc.GetRoute(r.PathValue("id"))
	if err != nil {
		writeServiceError(w, err)
		return
	}
	httpx.OK(w, route)
}

func (s *Server) updateRoute(w http.ResponseWriter, r *http.Request) {
	var req createRouteRequest
	if err := httpx.Decode(r, &req); err != nil {
		httpx.BadRequest(w, "请求体解析失败: "+err.Error())
		return
	}
	route, err := s.svc.UpdateRoute(r.PathValue("id"), model.Route{
		Name: req.Name, Description: req.Description, PointIDs: req.PointIDs, Assignee: req.Assignee,
	})
	if err != nil {
		writeServiceError(w, err)
		return
	}
	httpx.OK(w, route)
}

func (s *Server) archiveRoute(w http.ResponseWriter, r *http.Request) {
	route, err := s.svc.ArchiveRoute(r.PathValue("id"))
	if err != nil {
		writeServiceError(w, err)
		return
	}
	httpx.OK(w, route)
}

func (s *Server) deleteRoute(w http.ResponseWriter, r *http.Request) {
	if err := s.svc.DeleteRoute(r.PathValue("id")); err != nil {
		writeServiceError(w, err)
		return
	}
	httpx.NoContent(w)
}
