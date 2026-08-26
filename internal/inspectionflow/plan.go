package inspectionflow

import "context"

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

// copyReportValues 返回 values 的独立副本，使调用方后续修改自身的切片不会波及已保存的报告。
func copyReportValues(values []string) []string {
	return append(make([]string, 0, len(values)), values...)
}
