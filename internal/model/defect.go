package model

import (
	"strings"
	"time"
)

// 缺陷严重程度常量。
const (
	SeverityLow    = "low"
	SeverityMedium = "medium"
	SeverityHigh   = "high"
)

// 缺陷状态常量。
const (
	DefectOpen      = "open"
	DefectRepairing = "repairing"
	DefectResolved  = "resolved"
)

// defectTransitions 缺陷状态流转。
var defectTransitions = map[string]map[string]bool{
	DefectOpen:      {DefectRepairing: true, DefectResolved: true},
	DefectRepairing: {DefectResolved: true},
	DefectResolved:  {},
}

// CanTransitionDefect 判断缺陷状态是否可合法流转。
func CanTransitionDefect(from, to string) bool {
	if m, ok := defectTransitions[from]; ok {
		return m[to]
	}
	return false
}

// IsValidSeverity 判断严重程度是否合法。
func IsValidSeverity(s string) bool {
	switch s {
	case SeverityLow, SeverityMedium, SeverityHigh:
		return true
	default:
		return false
	}
}

// IsValidDefectStatus 判断缺陷状态是否合法。
func IsValidDefectStatus(s string) bool {
	switch s {
	case DefectOpen, DefectRepairing, DefectResolved:
		return true
	default:
		return false
	}
}

// Defect 巡检发现的设备缺陷。
type Defect struct {
	ID          string    `json:"id"`
	TaskID      string    `json:"task_id"`
	EquipmentID string    `json:"equipment_id"`
	Description string    `json:"description"`
	Severity    string    `json:"severity"`
	Status      string    `json:"status"`
	Reporter    string    `json:"reporter"`
	CreatedAt   time.Time `json:"created_at"`
	UpdatedAt   time.Time `json:"updated_at"`
}

// Validate 校验缺陷字段。
func (d *Defect) Validate() error {
	d.TaskID = strings.TrimSpace(d.TaskID)
	d.EquipmentID = strings.TrimSpace(d.EquipmentID)
	d.Description = strings.TrimSpace(d.Description)
	d.Reporter = strings.TrimSpace(d.Reporter)
	if d.TaskID == "" {
		return NewValidationError("task_id", "任务 ID 不能为空")
	}
	if d.EquipmentID == "" {
		return NewValidationError("equipment_id", "设备 ID 不能为空")
	}
	if d.Description == "" {
		return NewValidationError("description", "缺陷描述不能为空")
	}
	if d.Severity == "" {
		d.Severity = SeverityMedium
	}
	if !IsValidSeverity(d.Severity) {
		return NewValidationError("severity", "严重程度不合法")
	}
	if d.Status == "" {
		d.Status = DefectOpen
	}
	if !IsValidDefectStatus(d.Status) {
		return NewValidationError("status", "缺陷状态不合法")
	}
	return nil
}

// DefectFilter 缺陷筛选条件。
type DefectFilter struct {
	EquipmentID string
	Status      string
	Severity    string
}

// Match 判断缺陷是否命中筛选条件。
func (f DefectFilter) Match(d *Defect) bool {
	if f.EquipmentID != "" && d.EquipmentID != f.EquipmentID {
		return false
	}
	if f.Status != "" && d.Status != f.Status {
		return false
	}
	if f.Severity != "" && d.Severity != f.Severity {
		return false
	}
	return true
}
