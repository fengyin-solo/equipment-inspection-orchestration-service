package store

import (
	"inspection/internal/model"
)

func (s *MemoryStore) CreateDefect(d *model.Defect) error {
	s.mu.Lock()
	defer s.mu.Unlock()
	s.defects[d.ID] = d
	return nil
}

func (s *MemoryStore) GetDefect(id string) (*model.Defect, error) {
	s.mu.RLock()
	defer s.mu.RUnlock()
	d, ok := s.defects[id]
	if !ok {
		return nil, ErrNotFound
	}
	return d, nil
}

func (s *MemoryStore) ListDefects() []*model.Defect {
	s.mu.RLock()
	defer s.mu.RUnlock()
	list := make([]*model.Defect, 0, len(s.defects))
	for _, d := range s.defects {
		list = append(list, d)
	}
	return list
}

func (s *MemoryStore) UpdateDefect(d *model.Defect) error {
	s.mu.Lock()
	defer s.mu.Unlock()
	if _, ok := s.defects[d.ID]; !ok {
		return ErrNotFound
	}
	s.defects[d.ID] = d
	return nil
}

func (s *MemoryStore) DeleteDefect(id string) error {
	s.mu.Lock()
	defer s.mu.Unlock()
	if _, ok := s.defects[id]; !ok {
		return ErrNotFound
	}
	delete(s.defects, id)
	return nil
}
