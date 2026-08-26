package inspectionflow_test

import (
	"context"
	"testing"

	"inspection/internal/inspectionflow"
)

func TestParallelExecutorKeepsPlanOrder(t *testing.T) {
	releaseA, releaseB := make(chan struct{}), make(chan struct{})
	temperatureDone := make(chan struct{})
	startedB := make(chan struct{})
	plan := inspectionflow.NewPlan("route-10", []inspectionflow.Step{
		{Name: "pressure", Run: func(context.Context) (string, error) { <-releaseA; <-temperatureDone; return "pressure", nil }},
		{Name: "temperature", Run: func(context.Context) (string, error) { close(startedB); <-releaseB; close(temperatureDone); return "temperature", nil }},
	})
	result := make(chan inspectionflow.Report, 1)
	go func() { report, _ := (inspectionflow.ParallelExecutor{}).Run(context.Background(), plan); result <- report }()
	<-startedB
	close(releaseB)
	close(releaseA)
	report := <-result
	if len(report.Values) != 2 || report.Values[0] != "pressure" || report.Values[1] != "temperature" {
		t.Fatalf("parallel report must follow route order, values=%v", report.Values)
	}
}
