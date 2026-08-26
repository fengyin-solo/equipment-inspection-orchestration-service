package service

import (
	"sort"
	"time"

	"inspection/internal/model"
	"inspection/pkg/idgen"
)

// CreateRoute 创建巡检路线（校验巡检点均存在）。
func (s *Service) CreateRoute(input model.Route) (*model.Route, error) {
	if err := input.Validate(); err != nil {
		return nil, err
	}
	if err := s.validatePointIDs(input.PointIDs); err != nil {
		return nil, err
	}
	now := time.Now()
	r := &model.Route{
		ID:          idgen.Hex(),
		Name:        input.Name,
		Description: input.Description,
		PointIDs:    input.PointIDs,
		Assignee:    input.Assignee,
		Status:      model.RouteActive,
		CreatedAt:   now,
		UpdatedAt:   now,
	}
	if err := s.store.CreateRoute(r); err != nil {
		return nil, err
	}
	return r, nil
}

// GetRoute 获取单条路线。
func (s *Service) GetRoute(id string) (*model.Route, error) {
	return s.store.GetRoute(id)
}

// ListRoutes 分页列出路线。
func (s *Service) ListRoutes(filter model.RouteFilter, page, size int) ([]*model.Route, int, error) {
	all := s.store.ListRoutes()
	matched := make([]*model.Route, 0, len(all))
	for _, r := range all {
		if filter.Match(r) {
			matched = append(matched, r)
		}
	}
	sort.Slice(matched, func(i, j int) bool { return matched[i].CreatedAt.After(matched[j].CreatedAt) })
	return paginate(matched, page, size)
}

// UpdateRoute 更新路线。
func (s *Service) UpdateRoute(id string, input model.Route) (*model.Route, error) {
	existing, err := s.store.GetRoute(id)
	if err != nil {
		return nil, err
	}
	if err := input.Validate(); err != nil {
		return nil, err
	}
	if err := s.validatePointIDs(input.PointIDs); err != nil {
		return nil, err
	}
	existing.Name = input.Name
	existing.Description = input.Description
	existing.PointIDs = input.PointIDs
	existing.Assignee = input.Assignee
	existing.UpdatedAt = time.Now()
	if err := s.store.UpdateRoute(existing); err != nil {
		return nil, err
	}
	return existing, nil
}

// ArchiveRoute 归档路线 active -> archived。
func (s *Service) ArchiveRoute(id string) (*model.Route, error) {
	r, err := s.store.GetRoute(id)
	if err != nil {
		return nil, err
	}
	if !model.CanTransitionRoute(r.Status, model.RouteArchived) {
		return nil, model.NewValidationError("status", "路线已归档")
	}
	r.Status = model.RouteArchived
	r.UpdatedAt = time.Now()
	if err := s.store.UpdateRoute(r); err != nil {
		return nil, err
	}
	return r, nil
}

// DeleteRoute 删除路线。
func (s *Service) DeleteRoute(id string) error {
	return s.store.DeleteRoute(id)
}

func (s *Service) validatePointIDs(ids []string) error {
	for _, pid := range ids {
		if _, err := s.store.GetInspectionPoint(pid); err != nil {
			return err
		}
	}
	return nil
}
