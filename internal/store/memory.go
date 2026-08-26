package store

import (
	"sync"

	"inspection/internal/model"
)

// MemoryStore 基于内存的 Store 实现，使用读写锁保证并发安全。
type MemoryStore struct {
	mu               sync.RWMutex
	equipments       map[string]*model.Equipment
	inspectionPoints map[string]*model.InspectionPoint
	routes           map[string]*model.Route
	tasks            map[string]*model.Task
	results          map[string]*model.Result
	defects          map[string]*model.Defect
}

// NewMemoryStore 创建空的内存存储。
func NewMemoryStore() *MemoryStore {
	return &MemoryStore{
		equipments:       make(map[string]*model.Equipment),
		inspectionPoints: make(map[string]*model.InspectionPoint),
		routes:           make(map[string]*model.Route),
		tasks:            make(map[string]*model.Task),
		results:          make(map[string]*model.Result),
		defects:          make(map[string]*model.Defect),
	}
}

var _ Store = (*MemoryStore)(nil)
