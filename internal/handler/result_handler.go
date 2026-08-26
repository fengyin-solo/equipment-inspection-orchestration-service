package handler

import (
	"net/http"

	"inspection/internal/model"
	"inspection/pkg/httpx"
)

func (s *Server) registerResultRoutes(mux *http.ServeMux) {
	mux.HandleFunc("POST /api/results", s.createResult)
	mux.HandleFunc("GET /api/results", s.listResults)
	mux.HandleFunc("GET /api/results/{id}", s.getResult)
	mux.HandleFunc("DELETE /api/results/{id}", s.deleteResult)
}

type createResultRequest struct {
	TaskID  string `json:"task_id"`
	PointID string `json:"point_id"`
	Status  string `json:"status"`
	Value   string `json:"value"`
	Remark  string `json:"remark"`
}

func (s *Server) createResult(w http.ResponseWriter, r *http.Request) {
	var req createResultRequest
	if err := httpx.Decode(r, &req); err != nil {
		httpx.BadRequest(w, "请求体解析失败: "+err.Error())
		return
	}
	res, err := s.svc.CreateResult(model.Result{
		TaskID: req.TaskID, PointID: req.PointID, Status: req.Status, Value: req.Value, Remark: req.Remark,
	})
	if err != nil {
		writeServiceError(w, err)
		return
	}
	httpx.Created(w, res)
}

func (s *Server) listResults(w http.ResponseWriter, r *http.Request) {
	pp := httpx.ParsePagination(r, 20, s.maxPageSize())
	filter := model.ResultFilter{
		TaskID:  r.URL.Query().Get("task_id"),
		PointID: r.URL.Query().Get("point_id"),
		Status:  r.URL.Query().Get("status"),
	}
	items, total, err := s.svc.ListResults(filter, pp.Page, pp.Size)
	if err != nil {
		writeServiceError(w, err)
		return
	}
	httpx.OK(w, httpx.PageResult{
		Items:      items,
		Pagination: httpx.Pagination{Page: pp.Page, Size: pp.Size, Total: total},
	})
}

func (s *Server) getResult(w http.ResponseWriter, r *http.Request) {
	res, err := s.svc.GetResult(r.PathValue("id"))
	if err != nil {
		writeServiceError(w, err)
		return
	}
	httpx.OK(w, res)
}

func (s *Server) deleteResult(w http.ResponseWriter, r *http.Request) {
	if err := s.svc.DeleteResult(r.PathValue("id")); err != nil {
		writeServiceError(w, err)
		return
	}
	httpx.NoContent(w)
}
