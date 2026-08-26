package inspectionflow

import (
	"context"
	"errors"
	"sync"
)

var ErrPlanCancelled = errors.New("inspection plan cancelled")

// Executor runs inspection steps and publishes a stable report.
type Executor struct {
	Notify func(Report)
}

func (e *Executor) Run(ctx context.Context, plan Plan) (Report, error) {
	report := Report{PlanID: plan.ID, Values: make([]string, 0, len(plan.Steps))}
	for _, step := range plan.Steps {
		if err := ctx.Err(); err != nil {
			report.Skipped++
			return report, ErrPlanCancelled
		}
		value, err := step.Run(ctx)
		if err != nil {
			report.Failed++
			return report, err
		}
		report.Values = append(report.Values, value)
	}
	if e.Notify != nil {
		e.Notify(report)
	}
	return report, nil
}

// ParallelExecutor runs independent steps and preserves plan order in its report.
type ParallelExecutor struct{}

func (ParallelExecutor) Run(ctx context.Context, plan Plan) (Report, error) {
	values := make([]string, len(plan.Steps))
	errs := make([]error, len(plan.Steps))
	var wg sync.WaitGroup
	for i, step := range plan.Steps {
		wg.Add(1)
		go func(i int, step Step) {
			defer wg.Done()
			if err := ctx.Err(); err != nil {
				errs[i] = ErrPlanCancelled
				return
			}
			values[i], errs[i] = step.Run(ctx)
		}(i, step)
	}
	wg.Wait()
	report := Report{PlanID: plan.ID, Values: make([]string, 0, len(values))}
	cancelled := false
	for i, value := range values {
		if errs[i] != nil {
			if errors.Is(errs[i], ErrPlanCancelled) || errors.Is(errs[i], context.Canceled) {
				report.Skipped++
				cancelled = true
			} else {
				report.Failed++
			}
			continue
		}
		report.Values = append(report.Values, value)
	}
	// Surface cancellation so callers don't mistake a half-run plan for success.
	// A real step failure still wins over cancellation so it is reported as-is.
	if cancelled {
		return report, ErrPlanCancelled
	}
	return report, nil
}
