package model

import (
	"strings"
	"time"
)

// 设备状态常量。
const (
	EquipmentRunning     = "running"
	EquipmentIdle        = "idle"
	EquipmentMaintenance = "maintenance"
	EquipmentScrapped    = "scrapped"
)

// equipmentTransitions 设备状态流转。
var equipmentTransitions = map[string]map[string]bool{
	EquipmentRunning:     {EquipmentIdle: true, EquipmentMaintenance: true, EquipmentScrapped: true},
	EquipmentIdle:        {EquipmentRunning: true, EquipmentMaintenance: true, EquipmentScrapped: true},
	EquipmentMaintenance: {EquipmentRunning: true, EquipmentIdle: true},
	EquipmentScrapped:    {},
}

// CanTransitionEquipment 判断设备状态是否可合法流转。
func CanTransitionEquipment(from, to string) bool {
	if m, ok := equipmentTransitions[from]; ok {
		return m[to]
	}
	return false
}

// IsValidEquipmentStatus 判断设备状态是否合法。
func IsValidEquipmentStatus(s string) bool {
	switch s {
	case EquipmentRunning, EquipmentIdle, EquipmentMaintenance, EquipmentScrapped:
		return true
	default:
		return false
	}
}

// Equipment 待巡检设备。
type Equipment struct {
	ID           string    `json:"id"`
	Code         string    `json:"code"`
	Name         string    `json:"name"`
	Category     string    `json:"category"`
	Location     string    `json:"location"`
	Manufacturer string    `json:"manufacturer"`
	InstallDate  string    `json:"install_date"`
	Status       string    `json:"status"`
	CreatedAt    time.Time `json:"created_at"`
	UpdatedAt    time.Time `json:"updated_at"`
}

// Validate 校验设备字段。
func (e *Equipment) Validate() error {
	e.Code = strings.TrimSpace(e.Code)
	e.Name = strings.TrimSpace(e.Name)
	e.Category = strings.TrimSpace(e.Category)
	e.Location = strings.TrimSpace(e.Location)
	e.Manufacturer = strings.TrimSpace(e.Manufacturer)
	if e.Code == "" {
		return NewValidationError("code", "设备编号不能为空")
	}
	if e.Name == "" {
		return NewValidationError("name", "设备名称不能为空")
	}
	if e.Status == "" {
		e.Status = EquipmentRunning
	}
	if !IsValidEquipmentStatus(e.Status) {
		return NewValidationError("status", "设备状态不合法")
	}
	return nil
}

// EquipmentFilter 设备筛选条件。
type EquipmentFilter struct {
	Category string
	Status   string
	Keyword  string
}

// Match 判断设备是否命中筛选条件。
func (f EquipmentFilter) Match(e *Equipment) bool {
	if f.Category != "" && e.Category != f.Category {
		return false
	}
	if f.Status != "" && e.Status != f.Status {
		return false
	}
	if k := strings.ToLower(strings.TrimSpace(f.Keyword)); k != "" {
		if !strings.Contains(strings.ToLower(e.Name), k) &&
			!strings.Contains(strings.ToLower(e.Code), k) &&
			!strings.Contains(strings.ToLower(e.Location), k) {
			return false
		}
	}
	return true
}
