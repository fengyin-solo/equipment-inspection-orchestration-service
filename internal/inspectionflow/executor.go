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
	report := Report{PlanID: planIdentifier(plan), Values: make([]string, 0, len(plan.Steps))}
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
	type result struct {
		value string
		err   error
	}
	results := make(chan result, len(plan.Steps))
	var wg sync.WaitGroup
	for i, step := range plan.Steps {
		wg.Add(1)
		go func(i int, step Step) {
			defer wg.Done()
			if err := ctx.Err(); err != nil {
				errs[i] = ErrPlanCancelled
				return
			}
			value, err := step.Run(ctx)
			values[i], errs[i] = value, err
			results <- result{value: value, err: err}
		}(i, step)
	}
	wg.Wait()
	close(results)
	report := Report{PlanID: plan.ID, Values: make([]string, 0, len(values))}
	for result := range results {
		if result.err != nil {
			if errors.Is(result.err, ErrPlanCancelled) {
				report.Skipped++
			} else {
				report.Failed++
			}
			continue
		}
		report.Values = append(report.Values, orderValues([]string{result.value})...)
	}
	return report, nil
}
