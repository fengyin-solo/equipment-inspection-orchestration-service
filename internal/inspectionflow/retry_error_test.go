package inspectionflow_test

import (
	"context"
	"errors"
	"testing"

	"inspection/internal/inspectionflow"
)

func TestRetryExecutorPreservesFinalSensorError(t *testing.T) {
	want := errors.New("calibration rejected")
	_, err := (inspectionflow.RetryExecutor{}).Run(context.Background(), 2, func(context.Context) (string, error) { return "", want })
	if !errors.Is(err, want) {
		t.Fatalf("final inspection error must remain identifiable, err=%v", err)
	}
}
