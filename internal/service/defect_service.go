package service

import (
	"sort"
	"time"

	"inspection/internal/model"
	"inspection/pkg/idgen"
)

// CreateDefect 登记缺陷（校验任务与设备存在）。
func (s *Service) CreateDefect(input model.Defect) (*model.Defect, error) {
	if err := input.Validate(); err != nil {
		return nil, err
	}
	if _, err := s.store.GetTask(input.TaskID); err != nil {
		return nil, err
	}
	if _, err := s.store.GetEquipment(input.EquipmentID); err != nil {
		return nil, err
	}
	now := time.Now()
	d := &model.Defect{
		ID:          idgen.Hex(),
		TaskID:      input.TaskID,
		EquipmentID: input.EquipmentID,
		Description: input.Description,
		Severity:    input.Severity,
		Status:      model.DefectOpen,
		Reporter:    input.Reporter,
		CreatedAt:   now,
		UpdatedAt:   now,
	}
	if err := s.store.CreateDefect(d); err != nil {
		return nil, err
	}
	return d, nil
}

// GetDefect 获取单个缺陷。
func (s *Service) GetDefect(id string) (*model.Defect, error) {
	return s.store.GetDefect(id)
}

// ListDefects 分页列出缺陷。
func (s *Service) ListDefects(filter model.DefectFilter, page, size int) ([]*model.Defect, int, error) {
	all := s.store.ListDefects()
	matched := make([]*model.Defect, 0, len(all))
	for _, d := range all {
		if filter.Match(d) {
			matched = append(matched, d)
		}
	}
	sort.Slice(matched, func(i, j int) bool { return matched[i].CreatedAt.After(matched[j].CreatedAt) })
	return paginate(matched, page, size)
}

// StartRepair 开始维修 open -> repairing。
func (s *Service) StartRepair(id string) (*model.Defect, error) {
	return s.transitionDefect(id, model.DefectRepairing)
}

// ResolveDefect 解决缺陷 repairing/open -> resolved。
func (s *Service) ResolveDefect(id string) (*model.Defect, error) {
	return s.transitionDefect(id, model.DefectResolved)
}

func (s *Service) transitionDefect(id, target string) (*model.Defect, error) {
	d, err := s.store.GetDefect(id)
	if err != nil {
		return nil, err
	}
	if !model.CanTransitionDefect(d.Status, target) {
		return nil, model.NewValidationError("status", "当前状态不允许该操作")
	}
	d.Status = target
	d.UpdatedAt = time.Now()
	if err := s.store.UpdateDefect(d); err != nil {
		return nil, err
	}
	return d, nil
}

// UpdateDefect 更新缺陷描述与严重程度。
func (s *Service) UpdateDefect(id string, input model.Defect) (*model.Defect, error) {
	existing, err := s.store.GetDefect(id)
	if err != nil {
		return nil, err
	}
	if err := input.Validate(); err != nil {
		return nil, err
	}
	existing.Description = input.Description
	existing.Severity = input.Severity
	existing.UpdatedAt = time.Now()
	if err := s.store.UpdateDefect(existing); err != nil {
		return nil, err
	}
	return existing, nil
}

// DeleteDefect 删除缺陷。
func (s *Service) DeleteDefect(id string) error {
	return s.store.DeleteDefect(id)
}
