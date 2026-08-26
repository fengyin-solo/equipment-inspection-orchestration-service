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

// NewPlan builds an ordered inspection plan.
// It snapshots steps so each plan owns an independent slice: reusing or
// mutating the caller's steps afterwards cannot leak into an already-built plan.
func NewPlan(id string, steps []Step) Plan {
	cp := make([]Step, len(steps))
	copy(cp, steps)
	return Plan{ID: id, Steps: cp}
}

func planIdentifier(plan Plan) string { return plan.ID }
