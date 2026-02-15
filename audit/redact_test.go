package audit

import "testing"

func TestRedactor_DefaultBlocks(t *testing.T) {
	r := DefaultRedactor()
	out := r.Redact(map[string]string{
		"password": "1234",
		"token":    "abcd",
		"ok":       "yes",
	})
	if _, ok := out["password"]; ok {
		t.Fatalf("expected password removed")
	}
	if out["ok"] != "yes" {
		t.Fatalf("expected ok preserved")
	}
	if out["token"] == "abcd" || out["token"] == "" {
		t.Fatalf("expected token hashed, got %q", out["token"])
	}
}
