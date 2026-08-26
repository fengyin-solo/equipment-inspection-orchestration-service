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

// StepFailure 记录某个巡检步骤执行失败的具体信息，便于调用方定位点位并展示失败原因。
type StepFailure struct {
	Index  int
	Name   string
	Reason string
}

// Report is the public result of one plan execution.
type Report struct {
	PlanID   string
	Values   []string
	Failed   int
	Skipped  int
	Failures []StepFailure
}

func NewPlan(id string, steps []Step) Plan {
	owned := append([]Step(nil), steps...)
	return Plan{ID: id, Steps: owned}
}
