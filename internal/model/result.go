package model

import (
	"strings"
	"time"
)

// 巡检结果状态常量。
const (
	ResultNormal   = "normal"
	ResultAbnormal = "abnormal"
)

// IsValidResultStatus 判断巡检结果状态是否合法。
func IsValidResultStatus(s string) bool {
	return s == ResultNormal || s == ResultAbnormal
}

// Result 某巡检点的一次巡检结果。
type Result struct {
	ID         string    `json:"id"`
	TaskID     string    `json:"task_id"`
	PointID    string    `json:"point_id"`
	Status     string    `json:"status"`
	Value      string    `json:"value"`
	Remark     string    `json:"remark"`
	RecordedAt time.Time `json:"recorded_at"`
}

// Validate 校验巡检结果字段。
func (r *Result) Validate() error {
	r.TaskID = strings.TrimSpace(r.TaskID)
	r.PointID = strings.TrimSpace(r.PointID)
	r.Status = strings.TrimSpace(r.Status)
	r.Value = strings.TrimSpace(r.Value)
	r.Remark = strings.TrimSpace(r.Remark)
	if r.TaskID == "" {
		return NewValidationError("task_id", "任务 ID 不能为空")
	}
	if r.PointID == "" {
		return NewValidationError("point_id", "巡检点 ID 不能为空")
	}
	if r.Status == "" {
		r.Status = ResultNormal
	}
	if !IsValidResultStatus(r.Status) {
		return NewValidationError("status", "巡检结果状态不合法")
	}
	return nil
}

// ResultFilter 巡检结果筛选条件。
type ResultFilter struct {
	TaskID  string
	PointID string
	Status  string
}

// Match 判断巡检结果是否命中筛选条件。
func (f ResultFilter) Match(r *Result) bool {
	if f.TaskID != "" && r.TaskID != f.TaskID {
		return false
	}
	if f.PointID != "" && r.PointID != f.PointID {
		return false
	}
	if f.Status != "" && r.Status != f.Status {
		return false
	}
	return true
}
