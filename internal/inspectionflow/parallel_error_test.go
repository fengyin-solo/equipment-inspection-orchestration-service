package inspectionflow_test

import (
	"context"
	"errors"
	"testing"

	"inspection/internal/inspectionflow"
)

func TestParallelExecutorPropagatesStepError(t *testing.T) {
	want := errors.New("sensor disconnected")
	plan := inspectionflow.NewPlan("line-b", []inspectionflow.Step{
		{Name: "pressure", Run: func(context.Context) (string, error) { return "", want }},
		{Name: "temperature", Run: func(context.Context) (string, error) { return "72C", nil }},
	})
	report, err := (inspectionflow.ParallelExecutor{}).Run(context.Background(), plan)
	if !errors.Is(err, want) || report.Failed != 1 {
		t.Fatalf("step failure must reach caller, report=%+v err=%v", report, err)
	}
}
