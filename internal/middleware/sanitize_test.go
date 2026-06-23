package middleware

import "testing"

func TestSanitizeString_TrimsSpace(t *testing.T) {
	if got := SanitizeString("  hello  "); got != "hello" {
		t.Errorf("expected 'hello', got %q", got)
	}
}

func TestSanitizeString_RemovesControlChars(t *testing.T) {
	if got := SanitizeString("hi\x00there"); got != "hithere" {
		t.Errorf("expected 'hithere', got %q", got)
	}
}

func TestSanitizeCustomerName_Truncates(t *testing.T) {
	long := make([]byte, 200)
	for i := range long { long[i] = 'a' }
	result := SanitizeCustomerName(string(long))
	if len(result) > 100 {
		t.Errorf("expected max 100 chars, got %d", len(result))
	}
}
