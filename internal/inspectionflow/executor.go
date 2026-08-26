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
		// 采集可能在返回的瞬间被取消：取消后不再纳入新的巡检结果，也不发布报告。
		if err := ctx.Err(); err != nil {
			report.Skipped++
			return report, ErrPlanCancelled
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
			// 采集可能在返回的瞬间被取消：标记该步为已取消，丢弃这一份值。
			if ctx.Err() != nil {
				values[i] = ""
				errs[i] = ErrPlanCancelled
			}
		}(i, step)
	}
	wg.Wait()
	report := Report{PlanID: plan.ID, Values: make([]string, 0, len(values))}
	for i, value := range values {
		if errs[i] != nil {
			if errors.Is(errs[i], ErrPlanCancelled) {
				report.Skipped++
			} else {
				report.Failed++
			}
			continue
		}
		report.Values = append(report.Values, value)
	}
	// 任意一步命中取消即整体视为取消，取消后不产生完成结果。
	if ctx.Err() != nil {
		return report, ErrPlanCancelled
	}
	return report, nil
}
