package service

import (
	"sort"
	"time"

	"inspection/internal/model"
	"inspection/pkg/idgen"
)

// CreateResult 记录某巡检点的巡检结果（校验任务与巡检点存在，且任务进行中）。
func (s *Service) CreateResult(input model.Result) (*model.Result, error) {
	if err := input.Validate(); err != nil {
		return nil, err
	}
	task, err := s.store.GetTask(input.TaskID)
	if err != nil {
		return nil, err
	}
	if task.Status != model.TaskInProgress {
		return nil, model.NewValidationError("task_id", "仅进行中的任务可记录结果")
	}
	if _, err := s.store.GetInspectionPoint(input.PointID); err != nil {
		return nil, err
	}
	r := &model.Result{
		ID:         idgen.Hex(),
		TaskID:     input.TaskID,
		PointID:    input.PointID,
		Status:     input.Status,
		Value:      input.Value,
		Remark:     input.Remark,
		RecordedAt: time.Now(),
	}
	if err := s.store.CreateResult(r); err != nil {
		return nil, err
	}
	return r, nil
}

// GetResult 获取单条巡检结果。
func (s *Service) GetResult(id string) (*model.Result, error) {
	return s.store.GetResult(id)
}

// ListResults 分页列出巡检结果。
func (s *Service) ListResults(filter model.ResultFilter, page, size int) ([]*model.Result, int, error) {
	all := s.store.ListResults(filter.TaskID)
	matched := make([]*model.Result, 0, len(all))
	for _, r := range all {
		if filter.Match(r) {
			matched = append(matched, r)
		}
	}
	sort.Slice(matched, func(i, j int) bool { return matched[i].RecordedAt.After(matched[j].RecordedAt) })
	return paginate(matched, page, size)
}

// DeleteResult 删除巡检结果。
func (s *Service) DeleteResult(id string) error {
	return s.store.DeleteResult(id)
}
