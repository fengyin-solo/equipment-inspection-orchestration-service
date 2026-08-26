package inspectionflow

import (
	"context"
	"reflect"
)

// Step describes one inspection action in a plan.
type Step struct {
	Name string
	Run  func(context.Context) (string, error)
}

// Plan is an ordered inspection plan.
type Plan struct {
	ID    string
	Steps []Step
}

// Report is the public result of one plan execution.
type Report struct {
	PlanID  string
	Values  []string
	Failed  int
	Skipped int
}

func NewPlan(id string, steps []Step) Plan {
	owned := append([]Step(nil), steps...)
	return Plan{ID: id, Steps: owned}
}

func planIdentifier(plan Plan) string { return plan.ID }

// validatorPresent 判断校验器是否已配置且可用。
// 不能仅用 v != nil：当调用方传入具体类型的 nil 指针（如未配置的 *CodeValidator）时，
// 接口 v 持有 (类型, nil)，v != nil 为 true，会误判校验器存在而放行未校验的设备编号。
// 因此还需用 reflect 检测底层值是否为 nil。
func validatorPresent(v Validator) bool {
	if v == nil {
		return false
	}
	if rv := reflect.ValueOf(v); rv.Kind() == reflect.Pointer && rv.IsNil() {
		return false
	}
	return true
}
