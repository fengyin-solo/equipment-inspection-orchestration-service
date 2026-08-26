// Package store 定义数据访问接口与内存实现。
package store

import (
	"errors"

	"inspection/internal/model"
)

var (
	// ErrNotFound 表示记录不存在。
	ErrNotFound = errors.New("记录不存在")
	// ErrConflict 表示记录已存在或状态冲突。
	ErrConflict = errors.New("记录已存在或状态冲突")
)

// Store 聚合全部实体的数据访问方法，便于测试时替换实现。
type Store interface {
	// Equipment 设备
	CreateEquipment(e *model.Equipment) error
	GetEquipment(id string) (*model.Equipment, error)
	ListEquipments() []*model.Equipment
	UpdateEquipment(e *model.Equipment) error
	DeleteEquipment(id string) error

	// InspectionPoint 巡检点
	CreateInspectionPoint(p *model.InspectionPoint) error
	GetInspectionPoint(id string) (*model.InspectionPoint, error)
	ListInspectionPoints(equipmentID string) []*model.InspectionPoint
	UpdateInspectionPoint(p *model.InspectionPoint) error
	DeleteInspectionPoint(id string) error

	// Route 巡检路线
	CreateRoute(r *model.Route) error
	GetRoute(id string) (*model.Route, error)
	ListRoutes() []*model.Route
	UpdateRoute(r *model.Route) error
	DeleteRoute(id string) error

	// Task 巡检任务
	CreateTask(t *model.Task) error
	GetTask(id string) (*model.Task, error)
	ListTasks() []*model.Task
	UpdateTask(t *model.Task) error

	// Result 巡检结果
	CreateResult(r *model.Result) error
	GetResult(id string) (*model.Result, error)
	ListResults(taskID string) []*model.Result
	DeleteResult(id string) error

	// Defect 缺陷
	CreateDefect(d *model.Defect) error
	GetDefect(id string) (*model.Defect, error)
	ListDefects() []*model.Defect
	UpdateDefect(d *model.Defect) error
	DeleteDefect(id string) error
}
