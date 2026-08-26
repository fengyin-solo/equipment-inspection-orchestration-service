package inspectionflow_test

import (
	"context"
	"errors"
	"testing"

	"inspection/internal/inspectionflow"
)

func TestExecutorStopsAfterCancelledStep(t *testing.T) {
	ctx, cancel := context.WithCancel(context.Background())
	started, release := make(chan struct{}), make(chan struct{})
	plan := inspectionflow.NewPlan("compressor-1", []inspectionflow.Step{{Name: "pressure", Run: func(context.Context) (string, error) {
		close(started)
		<-release
		return "0.8MPa", nil
	}}})
	result := make(chan struct {
		report inspectionflow.Report
		err    error
	}, 1)
	go func() { report, err := (&inspectionflow.Executor{}).Run(ctx, plan); result <- struct { report inspectionflow.Report; err error }{report, err} }()
	<-started
	cancel()
	close(release)
	out := <-result
	if !errors.Is(out.err, inspectionflow.ErrPlanCancelled) || out.report.Skipped != 1 || len(out.report.Values) != 0 {
		t.Fatalf("cancelled inspection must be skipped, report=%+v err=%v", out.report, out.err)
	}
}
