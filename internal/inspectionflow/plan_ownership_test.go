package inspectionflow_test

import (
	"context"
	"testing"

	"inspection/internal/inspectionflow"
)

func TestNewPlanOwnsStepList(t *testing.T) {
	steps := make([]inspectionflow.Step, 1, 2)
	steps[0] = inspectionflow.Step{Name: "pressure", Run: func(context.Context) (string, error) { return "old", nil }}
	plan := inspectionflow.NewPlan("pump-1", steps)
	steps[0] = inspectionflow.Step{Name: "temperature", Run: func(context.Context) (string, error) { return "new", nil }}
	report, err := (&inspectionflow.Executor{}).Run(context.Background(), plan)
	if err != nil || len(report.Values) != 1 || report.Values[0] != "old" {
		t.Fatalf("plan changed when caller reused steps, report=%+v err=%v", report, err)
	}
}
