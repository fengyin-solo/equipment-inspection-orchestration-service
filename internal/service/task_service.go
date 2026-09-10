package service

import (
	"sort"
	"time"

	"inspection/internal/model"
	"inspection/pkg/idgen"
)

// CreateTask 创建巡检任务（校验路线存在）。
func (s *Service) CreateTask(input model.Task) (*model.Task, error) {
	if err := input.Validate(); err != nil {
		return nil, err
	}
	route, err := s.store.GetRoute(input.RouteID)
	if err != nil {
		return nil, err
	}
	if route.Status != model.RouteActive {
		return nil, model.NewValidationError("route_id", "路线已归档，无法创建任务")
	}
	now := time.Now()
	assignee := input.Assignee
	if assignee == "" {
		assignee = route.Assignee
	}
	t := &model.Task{
		ID:        idgen.Hex(),
		RouteID:   input.RouteID,
		Assignee:  assignee,
		PlannedAt: input.PlannedAt,
		Status:    model.TaskPending,
		CreatedAt: now,
		UpdatedAt: now,
	}
	if err := s.store.CreateTask(t); err != nil {
		return nil, err
	}
	return t, nil
}

// GetTask 获取单个任务。
func (s *Service) GetTask(id string) (*model.Task, error) {
	return s.store.GetTask(id)
}

// ListTasks 分页列出任务。
func (s *Service) ListTasks(filter model.TaskFilter, page, size int) ([]*model.Task, int, error) {
	all := s.store.ListTasks()
	matched := make([]*model.Task, 0, len(all))
	for _, t := range all {
		if filter.Match(t) {
			matched = append(matched, t)
		}
	}
	sort.Slice(matched, func(i, j int) bool { return matched[i].CreatedAt.After(matched[j].CreatedAt) })
	return paginate(matched, page, size)
}

// StartTask 开始任务 pending -> in_progress。
func (s *Service) StartTask(id string) (*model.Task, error) {
	t, err := s.store.GetTask(id)
	if err != nil {
		return nil, err
	}
	if !model.CanTransitionTask(t.Status, model.TaskInProgress) {
		return nil, model.NewValidationError("status", "当前状态不允许开始任务")
	}
	now := time.Now()
	t.Status = model.TaskInProgress
	t.StartedAt = &now
	t.UpdatedAt = now
	if err := s.store.UpdateTask(t); err != nil {
		return nil, err
	}
	return t, nil
}

// CompleteTask 完成任务 in_progress -> completed。
func (s *Service) CompleteTask(id string) (*model.Task, error) {
	t, err := s.store.GetTask(id)
	if err != nil {
		return nil, err
	}
	if !model.CanTransitionTask(t.Status, model.TaskCompleted) {
		return nil, model.NewValidationError("status", "当前状态不允许完成任务")
	}
	now := time.Now()
	t.Status = model.TaskCompleted
	t.FinishedAt = &now
	t.UpdatedAt = now
	if err := s.store.UpdateTask(t); err != nil {
		return nil, err
	}
	return t, nil
}

// CancelTask 取消任务。
func (s *Service) CancelTask(id string) (*model.Task, error) {
	t, err := s.store.GetTask(id)
	if err != nil {
		return nil, err
	}
	if t.IsTerminal() {
		return nil, model.NewValidationError("status", "任务已结束，无法取消")
	}
	now := time.Now()
	t.Status = model.TaskCancelled
	t.FinishedAt = &now
	t.UpdatedAt = now
	if err := s.store.UpdateTask(t); err != nil {
		return nil, err
	}
	return t, nil
}

// BatchCompleteTasks 批量完成任务。
func (s *Service) BatchCompleteTasks(ids []string) (int, error) {
	completed := 0
	for _, id := range ids {
		if _, err := s.CompleteTask(id); err == nil {
			completed++
		}
	}
	return completed, nil
}
