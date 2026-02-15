package audit

import (
	"testing"
	"time"
)

func TestValidate_Basics(t *testing.T) {
	e := NewEvent(
		Actor{Type: "USER", ID: "u1"},
		Action("transfer_submit"),
		Target{Type: "TRANSFER", ID: "t1"},
		time.Unix(1, 0),
	)

	if err := Validate(e, DefaultValidateOptions()); err != nil {
		t.Fatalf("unexpected err: %v", err)
	}
}
