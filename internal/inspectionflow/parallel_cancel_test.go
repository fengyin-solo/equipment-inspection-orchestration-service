package inspectionflow_test

import (
	"context"
	"errors"
	"testing"

	"inspection/internal/inspectionflow"
)

func TestParallelExecutorReportsCancellation(t *testing.T) {
	ctx, cancel := context.WithCancel(context.Background())
	cancel()
	plan := inspectionflow.NewPlan("line-a", []inspectionflow.Step{{Name: "temperature", Run: func(context.Context) (string, error) { return "", nil }}})
	report, err := (inspectionflow.ParallelExecutor{}).Run(ctx, plan)
	if !errors.Is(err, inspectionflow.ErrPlanCancelled) || report.Skipped != 1 || len(report.Values) != 0 {
		t.Fatalf("cancelled parallel plan must return cancellation, report=%+v err=%v", report, err)
	}
}
