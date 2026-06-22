package errors

import "testing"

func TestWithContext(t *testing.T) {
	orig := New(CodeNotFound, "order not found")
	wrapped := WithContext(orig, "PlaceOrder")
	if wrapped.Code != CodeNotFound {
		t.Errorf("expected code %d, got %d", CodeNotFound, wrapped.Code)
	}
	msg := wrapped.Error()
	if msg == "" {
		t.Error("expected non-empty error message")
	}
}

func TestIs_Match(t *testing.T) {
	err := New(CodeNotFound, "order not found")
	if !Is(err, ErrOrderNotFound) {
		t.Error("expected Is to return true for matching error")
	}
}

func TestIs_NoMatch(t *testing.T) {
	err := New(CodeInternal, "crash")
	if Is(err, ErrOrderNotFound) {
		t.Error("expected Is to return false for non-matching error")
	}
}
