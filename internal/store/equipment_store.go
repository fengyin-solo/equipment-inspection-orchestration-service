package store

import (
	"inspection/internal/model"
)

func (s *MemoryStore) CreateEquipment(e *model.Equipment) error {
	s.mu.Lock()
	defer s.mu.Unlock()
	for _, exist := range s.equipments {
		if exist.Code == e.Code {
			return ErrConflict
		}
	}
	s.equipments[e.ID] = e
	return nil
}

func (s *MemoryStore) GetEquipment(id string) (*model.Equipment, error) {
	s.mu.RLock()
	defer s.mu.RUnlock()
	e, ok := s.equipments[id]
	if !ok {
		return nil, ErrNotFound
	}
	return e, nil
}

func (s *MemoryStore) ListEquipments() []*model.Equipment {
	s.mu.RLock()
	defer s.mu.RUnlock()
	list := make([]*model.Equipment, 0, len(s.equipments))
	for _, e := range s.equipments {
		list = append(list, e)
	}
	return list
}

func (s *MemoryStore) UpdateEquipment(e *model.Equipment) error {
	s.mu.Lock()
	defer s.mu.Unlock()
	if _, ok := s.equipments[e.ID]; !ok {
		return ErrNotFound
	}
	for _, exist := range s.equipments {
		if exist.ID != e.ID && exist.Code == e.Code {
			return ErrConflict
		}
	}
	s.equipments[e.ID] = e
	return nil
}

func (s *MemoryStore) DeleteEquipment(id string) error {
	s.mu.Lock()
	defer s.mu.Unlock()
	if _, ok := s.equipments[id]; !ok {
		return ErrNotFound
	}
	delete(s.equipments, id)
	return nil
}
