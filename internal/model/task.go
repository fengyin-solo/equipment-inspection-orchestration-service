package model

import (
	"strings"
	"time"
)

// 巡检任务状态常量。
const (
	TaskPending    = "pending"
	TaskInProgress = "in_progress"
	TaskCompleted  = "completed"
	TaskCancelled  = "cancelled"
)

// taskTransitions 任务状态流转。
var taskTransitions = map[string]map[string]bool{
	TaskPending:    {TaskInProgress: true, TaskCancelled: true},
	TaskInProgress: {TaskCompleted: true, TaskCancelled: true},
	TaskCompleted:  {},
	TaskCancelled:  {},
}

// CanTransitionTask 判断任务状态是否可合法流转。
func CanTransitionTask(from, to string) bool {
	if m, ok := taskTransitions[from]; ok {
		return m[to]
	}
	return false
}

// IsValidTaskStatus 判断任务状态是否合法。
func IsValidTaskStatus(s string) bool {
	switch s {
	case TaskPending, TaskInProgress, TaskCompleted, TaskCancelled:
		return true
	default:
		return false
	}
}

// Task 一次巡检任务。
type Task struct {
	ID         string     `json:"id"`
	RouteID    string     `json:"route_id"`
	Assignee   string     `json:"assignee"`
	PlannedAt  *time.Time `json:"planned_at"`
	Status     string     `json:"status"`
	StartedAt  *time.Time `json:"started_at"`
	FinishedAt *time.Time `json:"finished_at"`
	CreatedAt  time.Time  `json:"created_at"`
	UpdatedAt  time.Time  `json:"updated_at"`
}

// Validate 校验任务字段。
func (t *Task) Validate() error {
	t.RouteID = strings.TrimSpace(t.RouteID)
	t.Assignee = strings.TrimSpace(t.Assignee)
	if t.RouteID == "" {
		return NewValidationError("route_id", "路线 ID 不能为空")
	}
	if t.Status == "" {
		t.Status = TaskPending
	}
	if !IsValidTaskStatus(t.Status) {
		return NewValidationError("status", "任务状态不合法")
	}
	return nil
}

// IsTerminal 判断是否为终态。
func (t *Task) IsTerminal() bool {
	return t.Status == TaskCompleted || t.Status == TaskCancelled
}

// TaskFilter 任务筛选条件。
type TaskFilter struct {
	RouteID  string
	Status   string
	Assignee string
}

// Match 判断任务是否命中筛选条件。
func (f TaskFilter) Match(t *Task) bool {
	if f.RouteID != "" && t.RouteID != f.RouteID {
		return false
	}
	if f.Status != "" && t.Status != f.Status {
		return false
	}
	if f.Assignee != "" && t.Assignee != f.Assignee {
		return false
	}
	return true
}
