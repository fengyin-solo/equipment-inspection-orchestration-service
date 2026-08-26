package inspectionflow

import (
	"context"
	"errors"
	"fmt"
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

// ErrAttemptsExhausted is the sentinel returned when all inspection attempts fail.
// It wraps the last underlying error so callers can recover the original cause
// (e.g. a calibration rejection) via errors.Is/errors.As.
var ErrAttemptsExhausted = errors.New("inspection attempts exhausted")

// finalError reports that the retry budget is spent while preserving the last
// concrete error as its cause. Callers still see "inspection attempts exhausted"
// but can unwrap to the original failure (calibration rejection, device fault, ...).
func finalError(err error) error {
	if err == nil {
		return ErrAttemptsExhausted
	}
	return fmt.Errorf("inspection attempts exhausted: %w", err)
}
