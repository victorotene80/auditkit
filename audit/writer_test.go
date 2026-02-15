package audit

import (
	"context"
	"testing"
	"time"
)

type memWriter struct{ got Event }

func (m *memWriter) Write(ctx context.Context, e Event) error {
	m.got = e
	return nil
}

func TestSafeWriter_RedactsThenWrites(t *testing.T) {
	inner := &memWriter{}
	sw := NewSafeWriter(inner, DefaultRedactor(), DefaultValidateOptions())

	e := NewEvent(
		Actor{Type: "USER", ID: "u1"},
		Action("AUTH_LOGIN"),
		Target{Type: "SESSION", ID: "s1"},
		time.Unix(1, 0),
	).WithMeta(map[string]string{"password": "x", "ok": "1"})

	if err := sw.Write(context.Background(), e); err != nil {
		t.Fatalf("unexpected err: %v", err)
	}
	if _, ok := inner.got.Meta["password"]; ok {
		t.Fatalf("expected password removed")
	}
	if inner.got.Meta["ok"] != "1" {
		t.Fatalf("expected ok preserved")
	}
}
