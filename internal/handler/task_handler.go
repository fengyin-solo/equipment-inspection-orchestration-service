package handler

import (
	"net/http"
	"time"

	"inspection/internal/model"
	"inspection/pkg/httpx"
)

func (s *Server) registerTaskRoutes(mux *http.ServeMux) {
	mux.HandleFunc("POST /api/tasks", s.createTask)
	mux.HandleFunc("GET /api/tasks", s.listTasks)
	mux.HandleFunc("GET /api/tasks/{id}", s.getTask)
	mux.HandleFunc("POST /api/tasks/{id}/start", s.startTask)
	mux.HandleFunc("POST /api/tasks/{id}/complete", s.completeTask)
	mux.HandleFunc("POST /api/tasks/{id}/cancel", s.cancelTask)
	mux.HandleFunc("POST /api/tasks/batch-complete", s.batchCompleteTasks)
}

type createTaskRequest struct {
	RouteID   string `json:"route_id"`
	Assignee  string `json:"assignee"`
	PlannedAt string `json:"planned_at"`
}

func (s *Server) createTask(w http.ResponseWriter, r *http.Request) {
	var req createTaskRequest
	if err := httpx.Decode(r, &req); err != nil {
		httpx.BadRequest(w, "请求体解析失败: "+err.Error())
		return
	}
	var plannedAt *time.Time
	if req.PlannedAt != "" {
		if t, err := time.Parse(time.RFC3339, req.PlannedAt); err == nil {
			plannedAt = &t
		}
	}
	task, err := s.svc.CreateTask(model.Task{RouteID: req.RouteID, Assignee: req.Assignee, PlannedAt: plannedAt})
	if err != nil {
		writeServiceError(w, err)
		return
	}
	httpx.Created(w, task)
}

func (s *Server) listTasks(w http.ResponseWriter, r *http.Request) {
	pp := httpx.ParsePagination(r, 20, s.maxPageSize())
	filter := model.TaskFilter{
		RouteID:  r.URL.Query().Get("route_id"),
		Status:   r.URL.Query().Get("status"),
		Assignee: r.URL.Query().Get("assignee"),
	}
	items, total, err := s.svc.ListTasks(filter, pp.Page, pp.Size)
	if err != nil {
		writeServiceError(w, err)
		return
	}
	httpx.OK(w, httpx.PageResult{
		Items:      items,
		Pagination: httpx.Pagination{Page: pp.Page, Size: pp.Size, Total: total},
	})
}

func (s *Server) getTask(w http.ResponseWriter, r *http.Request) {
	task, err := s.svc.GetTask(r.PathValue("id"))
	if err != nil {
		writeServiceError(w, err)
		return
	}
	httpx.OK(w, task)
}

func (s *Server) startTask(w http.ResponseWriter, r *http.Request) {
	task, err := s.svc.StartTask(r.PathValue("id"))
	if err != nil {
		writeServiceError(w, err)
		return
	}
	httpx.OK(w, task)
}

func (s *Server) completeTask(w http.ResponseWriter, r *http.Request) {
	task, err := s.svc.CompleteTask(r.PathValue("id"))
	if err != nil {
		writeServiceError(w, err)
		return
	}
	httpx.OK(w, task)
}

func (s *Server) cancelTask(w http.ResponseWriter, r *http.Request) {
	task, err := s.svc.CancelTask(r.PathValue("id"))
	if err != nil {
		writeServiceError(w, err)
		return
	}
	httpx.OK(w, task)
}

type batchCompleteRequest struct {
	IDs []string `json:"ids"`
}

func (s *Server) batchCompleteTasks(w http.ResponseWriter, r *http.Request) {
	var req batchCompleteRequest
	if err := httpx.Decode(r, &req); err != nil {
		httpx.BadRequest(w, "请求体解析失败: "+err.Error())
		return
	}
	count, err := s.svc.BatchCompleteTasks(req.IDs)
	if err != nil {
		writeServiceError(w, err)
		return
	}
	httpx.OK(w, map[string]interface{}{"completed": count})
}
