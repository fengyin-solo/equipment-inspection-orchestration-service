package handler

import (
	"net/http"

	"inspection/pkg/httpx"
)

func (s *Server) registerStatsRoutes(mux *http.ServeMux) {
	mux.HandleFunc("GET /api/stats/overview", s.statsOverview)
	mux.HandleFunc("GET /api/stats/categories", s.statsCategories)
	mux.HandleFunc("GET /api/stats/severities", s.statsSeverities)
	mux.HandleFunc("GET /api/stats/assignees", s.statsAssignees)
}

func (s *Server) statsOverview(w http.ResponseWriter, r *http.Request) {
	ov, err := s.svc.Overview()
	if err != nil {
		writeServiceError(w, err)
		return
	}
	httpx.OK(w, ov)
}

func (s *Server) statsCategories(w http.ResponseWriter, r *http.Request) {
	stats, err := s.svc.CategoryStats()
	if err != nil {
		writeServiceError(w, err)
		return
	}
	httpx.OK(w, stats)
}

func (s *Server) statsSeverities(w http.ResponseWriter, r *http.Request) {
	stats, err := s.svc.SeverityStats()
	if err != nil {
		writeServiceError(w, err)
		return
	}
	httpx.OK(w, stats)
}

func (s *Server) statsAssignees(w http.ResponseWriter, r *http.Request) {
	stats, err := s.svc.AssigneeStats()
	if err != nil {
		writeServiceError(w, err)
		return
	}
	httpx.OK(w, stats)
}
