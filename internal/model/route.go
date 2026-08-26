package model

import (
	"strings"
	"time"
)

// 巡检路线状态常量。
const (
	RouteActive   = "active"
	RouteArchived = "archived"
)

// routeTransitions 路线状态流转。
var routeTransitions = map[string]map[string]bool{
	RouteActive:   {RouteArchived: true},
	RouteArchived: {},
}

// CanTransitionRoute 判断路线状态是否可合法流转。
func CanTransitionRoute(from, to string) bool {
	if m, ok := routeTransitions[from]; ok {
		return m[to]
	}
	return false
}

// Route 巡检路线（串起多个巡检点）。
type Route struct {
	ID          string    `json:"id"`
	Name        string    `json:"name"`
	Description string    `json:"description"`
	PointIDs    []string  `json:"point_ids"`
	Assignee    string    `json:"assignee"`
	Status      string    `json:"status"`
	CreatedAt   time.Time `json:"created_at"`
	UpdatedAt   time.Time `json:"updated_at"`
}

// Validate 校验路线字段。
func (r *Route) Validate() error {
	r.Name = strings.TrimSpace(r.Name)
	r.Description = strings.TrimSpace(r.Description)
	r.Assignee = strings.TrimSpace(r.Assignee)
	if r.Name == "" {
		return NewValidationError("name", "路线名称不能为空")
	}
	if len(r.PointIDs) == 0 {
		return NewValidationError("point_ids", "路线至少需要包含一个巡检点")
	}
	if r.Status == "" {
		r.Status = RouteActive
	}
	if r.Status != RouteActive && r.Status != RouteArchived {
		return NewValidationError("status", "路线状态不合法")
	}
	return nil
}

// RouteFilter 路线筛选条件。
type RouteFilter struct {
	Status   string
	Assignee string
}

// Match 判断路线是否命中筛选条件。
func (f RouteFilter) Match(r *Route) bool {
	if f.Status != "" && r.Status != f.Status {
		return false
	}
	if f.Assignee != "" && r.Assignee != f.Assignee {
		return false
	}
	return true
}
