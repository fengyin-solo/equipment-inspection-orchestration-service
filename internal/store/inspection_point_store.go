package store

import (
	"inspection/internal/model"
)

func (s *MemoryStore) CreateInspectionPoint(p *model.InspectionPoint) error {
	s.mu.Lock()
	defer s.mu.Unlock()
	s.inspectionPoints[p.ID] = p
	return nil
}

func (s *MemoryStore) GetInspectionPoint(id string) (*model.InspectionPoint, error) {
	s.mu.RLock()
	defer s.mu.RUnlock()
	p, ok := s.inspectionPoints[id]
	if !ok {
		return nil, ErrNotFound
	}
	return p, nil
}

func (s *MemoryStore) ListInspectionPoints(equipmentID string) []*model.InspectionPoint {
	s.mu.RLock()
	defer s.mu.RUnlock()
	list := make([]*model.InspectionPoint, 0)
	for _, p := range s.inspectionPoints {
		if equipmentID == "" || p.EquipmentID == equipmentID {
			list = append(list, p)
		}
	}
	return list
}

func (s *MemoryStore) UpdateInspectionPoint(p *model.InspectionPoint) error {
	s.mu.Lock()
	defer s.mu.Unlock()
	if _, ok := s.inspectionPoints[p.ID]; !ok {
		return ErrNotFound
	}
	s.inspectionPoints[p.ID] = p
	return nil
}

func (s *MemoryStore) DeleteInspectionPoint(id string) error {
	s.mu.Lock()
	defer s.mu.Unlock()
	if _, ok := s.inspectionPoints[id]; !ok {
		return ErrNotFound
	}
	delete(s.inspectionPoints, id)
	return nil
}
