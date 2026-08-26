package inspectionflow

import (
	"context"
	"errors"
	"sync"
)

// RetryExecutor retries a transient inspection action without crossing cancellation.
type RetryExecutor struct{}

func (RetryExecutor) Run(ctx context.Context, attempts int, fn func(context.Context) (string, error)) (string, error) {
	if attempts < 1 {
		attempts = 1
	}
	var err error
	for i := 0; i < attempts; i++ {
		if ctx.Err() != nil {
			return "", ErrPlanCancelled
		}
		value, callErr := fn(ctx)
		if callErr == nil {
			// 采集可能在返回的瞬间被取消：取消后不产出新的值。
			if ctx.Err() != nil {
				return "", ErrPlanCancelled
			}
			return value, nil
		}
		err = callErr
	}
	return "", err
}

// Recorder stores completed reports and returns immutable snapshots.
type Recorder struct {
	mu      sync.RWMutex
	reports []Report
}

func (r *Recorder) Add(report Report) {
	r.mu.Lock()
	defer r.mu.Unlock()
	r.reports = append(r.reports, Report{PlanID: report.PlanID, Values: append([]string(nil), report.Values...), Failed: report.Failed, Skipped: report.Skipped})
}

func (r *Recorder) Snapshot() []Report {
	r.mu.RLock()
	defer r.mu.RUnlock()
	out := make([]Report, len(r.reports))
	for i, report := range r.reports {
		out[i] = Report{PlanID: report.PlanID, Values: append([]string(nil), report.Values...), Failed: report.Failed, Skipped: report.Skipped}
	}
	return out
}

// Validator is used by the inspection intake path.
type Validator interface {
	Validate(string) error
}

type CodeValidator struct{}

func (CodeValidator) Validate(code string) error {
	if code == "" {
		return errors.New("inspection code is empty")
	}
	return nil
}

func ValidateWith(v Validator, code string) error {
	if v == nil {
		return errors.New("validator unavailable")
	}
	return v.Validate(code)
}
