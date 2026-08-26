package inspectionflow_test

import (
	"testing"

	"inspection/internal/inspectionflow"
)

func TestRecorderSnapshotIsolatedFromCaller(t *testing.T) {
	report := inspectionflow.Report{PlanID: "route-7", Values: []string{"pressure=0.8MPa"}}
	var recorder inspectionflow.Recorder
	recorder.Add(report)
	report.Values[0] = "pressure=9.9MPa"
	snapshot := recorder.Snapshot()
	if len(snapshot) != 1 || len(snapshot[0].Values) != 1 || snapshot[0].Values[0] != "pressure=0.8MPa" {
		t.Fatalf("stored inspection result was changed by caller, snapshot=%+v", snapshot)
	}
}
