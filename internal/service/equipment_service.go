package service

import (
	"sort"
	"time"

	"inspection/internal/model"
	"inspection/pkg/idgen"
)

// CreateEquipment 创建设备（按编号保证唯一）。
func (s *Service) CreateEquipment(input model.Equipment) (*model.Equipment, error) {
	if err := input.Validate(); err != nil {
		return nil, err
	}
	now := time.Now()
	e := &model.Equipment{
		ID:           idgen.Hex(),
		Code:         input.Code,
		Name:         input.Name,
		Category:     input.Category,
		Location:     input.Location,
		Manufacturer: input.Manufacturer,
		InstallDate:  input.InstallDate,
		Status:       model.EquipmentRunning,
		CreatedAt:    now,
		UpdatedAt:    now,
	}
	if err := s.store.CreateEquipment(e); err != nil {
		return nil, err
	}
	return e, nil
}

// GetEquipment 获取单个设备。
func (s *Service) GetEquipment(id string) (*model.Equipment, error) {
	return s.store.GetEquipment(id)
}

// ListEquipments 分页列出设备。
func (s *Service) ListEquipments(filter model.EquipmentFilter, page, size int) ([]*model.Equipment, int, error) {
	all := s.store.ListEquipments()
	matched := make([]*model.Equipment, 0, len(all))
	for _, e := range all {
		if filter.Match(e) {
			matched = append(matched, e)
		}
	}
	sort.Slice(matched, func(i, j int) bool { return matched[i].CreatedAt.After(matched[j].CreatedAt) })
	return paginate(matched, page, size)
}

// UpdateEquipment 更新设备基础信息。
func (s *Service) UpdateEquipment(id string, input model.Equipment) (*model.Equipment, error) {
	existing, err := s.store.GetEquipment(id)
	if err != nil {
		return nil, err
	}
	if err := input.Validate(); err != nil {
		return nil, err
	}
	existing.Code = input.Code
	existing.Name = input.Name
	existing.Category = input.Category
	existing.Location = input.Location
	existing.Manufacturer = input.Manufacturer
	existing.InstallDate = input.InstallDate
	existing.UpdatedAt = time.Now()
	if err := s.store.UpdateEquipment(existing); err != nil {
		return nil, err
	}
	return existing, nil
}

// TransitionEquipment 流转设备状态。
func (s *Service) TransitionEquipment(id, target string) (*model.Equipment, error) {
	e, err := s.store.GetEquipment(id)
	if err != nil {
		return nil, err
	}
	if !model.CanTransitionEquipment(e.Status, target) {
		return nil, model.NewValidationError("status", "当前状态不允许流转到目标状态")
	}
	e.Status = target
	e.UpdatedAt = time.Now()
	if err := s.store.UpdateEquipment(e); err != nil {
		return nil, err
	}
	return e, nil
}

// DeleteEquipment 删除设备（级联删除其巡检点）。
func (s *Service) DeleteEquipment(id string) error {
	if _, err := s.store.GetEquipment(id); err != nil {
		return err
	}
	for _, p := range s.store.ListInspectionPoints(id) {
		_ = s.store.DeleteInspectionPoint(p.ID)
	}
	return s.store.DeleteEquipment(id)
}
