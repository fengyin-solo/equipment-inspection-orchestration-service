package inspectionflow

import (
	"context"
	"errors"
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

func finalError(err error) error { return errors.New("inspection attempts exhausted") }
