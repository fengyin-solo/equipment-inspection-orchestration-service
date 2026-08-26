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
	for i, step := range plan.Steps {
		if err := ctx.Err(); err != nil {
			report.Skipped++
			return report, ErrPlanCancelled
		}
		value, err := step.Run(ctx)
		if err != nil {
			report.Failed++
			report.Failures = append(report.Failures, StepFailure{
				Index:  i,
				Name:   step.Name,
				Reason: err.Error(),
			})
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
	var firstErr error
	for i, value := range values {
		if errs[i] != nil {
			if errors.Is(errs[i], ErrPlanCancelled) {
				report.Skipped++
			} else {
				report.Failed++
				report.Failures = append(report.Failures, StepFailure{
					Index:  i,
					Name:   plan.Steps[i].Name,
					Reason: errs[i].Error(),
				})
				if firstErr == nil {
					firstErr = errs[i]
				}
			}
			continue
		}
		report.Values = append(report.Values, value)
	}
	return report, firstErr
}
