package inspectionflow_test

import (
	"context"
	"errors"
	"testing"

	"inspection/internal/inspectionflow"
)

func TestRetryExecutorStopsAfterCancellation(t *testing.T) {
	ctx, cancel := context.WithCancel(context.Background())
	calls := 0
	value, err := (inspectionflow.RetryExecutor{}).Run(ctx, 3, func(context.Context) (string, error) {
		calls++
		if calls == 1 {
			cancel()
			return "", errors.New("temporary sensor timeout")
		}
		return "unexpected retry", nil
	})
	if !errors.Is(err, inspectionflow.ErrPlanCancelled) || value != "" || calls != 1 {
		t.Fatalf("cancelled retry must stop before another sensor call, value=%q err=%v calls=%d", value, err, calls)
	}
}
