package store

import (
	"inspection/internal/model"
)

func (s *MemoryStore) CreateResult(r *model.Result) error {
	s.mu.Lock()
	defer s.mu.Unlock()
	s.results[r.ID] = r
	return nil
}

func (s *MemoryStore) GetResult(id string) (*model.Result, error) {
	s.mu.RLock()
	defer s.mu.RUnlock()
	r, ok := s.results[id]
	if !ok {
		return nil, ErrNotFound
	}
	return r, nil
}

func (s *MemoryStore) ListResults(taskID string) []*model.Result {
	s.mu.RLock()
	defer s.mu.RUnlock()
	list := make([]*model.Result, 0)
	for _, r := range s.results {
		if taskID == "" || r.TaskID == taskID {
			list = append(list, r)
		}
	}
	return list
}

func (s *MemoryStore) DeleteResult(id string) error {
	s.mu.Lock()
	defer s.mu.Unlock()
	if _, ok := s.results[id]; !ok {
		return ErrNotFound
	}
	delete(s.results, id)
	return nil
}
