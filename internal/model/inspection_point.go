package model

import (
	"strings"
	"time"
)

// InspectionPoint 设备上的巡检点。
type InspectionPoint struct {
	ID          string    `json:"id"`
	Name        string    `json:"name"`
	Location    string    `json:"location"`
	EquipmentID string    `json:"equipment_id"`
	Method      string    `json:"method"`
	Frequency   string    `json:"frequency"`
	CreatedAt   time.Time `json:"created_at"`
	UpdatedAt   time.Time `json:"updated_at"`
}

// Validate 校验巡检点字段。
func (p *InspectionPoint) Validate() error {
	p.Name = strings.TrimSpace(p.Name)
	p.Location = strings.TrimSpace(p.Location)
	p.EquipmentID = strings.TrimSpace(p.EquipmentID)
	p.Method = strings.TrimSpace(p.Method)
	p.Frequency = strings.TrimSpace(p.Frequency)
	if p.Name == "" {
		return NewValidationError("name", "巡检点名称不能为空")
	}
	if p.Method == "" {
		return NewValidationError("method", "巡检方式不能为空")
	}
	return nil
}

// InspectionPointFilter 巡检点筛选条件。
type InspectionPointFilter struct {
	EquipmentID string
}

// Match 判断巡检点是否命中筛选条件。
func (f InspectionPointFilter) Match(p *InspectionPoint) bool {
	if f.EquipmentID != "" && p.EquipmentID != f.EquipmentID {
		return false
	}
	return true
}
