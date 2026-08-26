package service

import (
	"sort"
	"time"

	"inspection/internal/model"
	"inspection/pkg/idgen"
)

// CreateInspectionPoint 创建巡检点（可选关联设备）。
func (s *Service) CreateInspectionPoint(input model.InspectionPoint) (*model.InspectionPoint, error) {
	if err := input.Validate(); err != nil {
		return nil, err
	}
	if input.EquipmentID != "" {
		if _, err := s.store.GetEquipment(input.EquipmentID); err != nil {
			return nil, err
		}
	}
	now := time.Now()
	p := &model.InspectionPoint{
		ID:          idgen.Hex(),
		Name:        input.Name,
		Location:    input.Location,
		EquipmentID: input.EquipmentID,
		Method:      input.Method,
		Frequency:   input.Frequency,
		CreatedAt:   now,
		UpdatedAt:   now,
	}
	if err := s.store.CreateInspectionPoint(p); err != nil {
		return nil, err
	}
	return p, nil
}

// GetInspectionPoint 获取单个巡检点。
func (s *Service) GetInspectionPoint(id string) (*model.InspectionPoint, error) {
	return s.store.GetInspectionPoint(id)
}

// ListInspectionPoints 分页列出巡检点。
func (s *Service) ListInspectionPoints(filter model.InspectionPointFilter, page, size int) ([]*model.InspectionPoint, int, error) {
	all := s.store.ListInspectionPoints(filter.EquipmentID)
	sort.Slice(all, func(i, j int) bool { return all[i].CreatedAt.After(all[j].CreatedAt) })
	return paginate(all, page, size)
}

// UpdateInspectionPoint 更新巡检点。
func (s *Service) UpdateInspectionPoint(id string, input model.InspectionPoint) (*model.InspectionPoint, error) {
	existing, err := s.store.GetInspectionPoint(id)
	if err != nil {
		return nil, err
	}
	if err := input.Validate(); err != nil {
		return nil, err
	}
	if input.EquipmentID != "" {
		if _, err := s.store.GetEquipment(input.EquipmentID); err != nil {
			return nil, err
		}
	}
	existing.Name = input.Name
	existing.Location = input.Location
	existing.EquipmentID = input.EquipmentID
	existing.Method = input.Method
	existing.Frequency = input.Frequency
	existing.UpdatedAt = time.Now()
	if err := s.store.UpdateInspectionPoint(existing); err != nil {
		return nil, err
	}
	return existing, nil
}

// DeleteInspectionPoint 删除巡检点。
func (s *Service) DeleteInspectionPoint(id string) error {
	return s.store.DeleteInspectionPoint(id)
}
