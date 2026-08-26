package inspectionflow_test

import (
	"context"
	"errors"
	"testing"

	"inspection/internal/inspectionflow"
)

func TestExecutorDoesNotNotifyCancelledPlan(t *testing.T) {
	ctx, cancel := context.WithCancel(context.Background())
	cancel()
	notified := 0
	plan := inspectionflow.NewPlan("route-9", []inspectionflow.Step{{Name: "flow", Run: func(context.Context) (string, error) { return "ok", nil }}})
	_, err := (&inspectionflow.Executor{Notify: func(inspectionflow.Report) { notified++ }}).Run(ctx, plan)
	if !errors.Is(err, inspectionflow.ErrPlanCancelled) || notified != 0 {
		t.Fatalf("cancelled inspection must not publish a report, err=%v notified=%d", err, notified)
	}
}
