package inspectionflow_test

import (
	"testing"

	"inspection/internal/inspectionflow"
)

type optionalValidator struct{}

func (*optionalValidator) Validate(string) error { return nil }

func TestNilInspectionValidatorIsRejected(t *testing.T) {
	var validator *optionalValidator
	if err := inspectionflow.ValidateWith(validator, "EQ-7"); err == nil {
		t.Fatal("nil inspection validator must not silently accept a code")
	}
}
