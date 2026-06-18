package errors

import "testing"

func TestAppError_Error_WithCause(t *testing.T) {
	inner := New(CodeInternal, "inner")
	outer := Wrap(CodeInternal, "outer", inner)
	if outer.Error() == "" {
		t.Error("expected non-empty error string")
	}
}

func TestAppError_Error_NoCause(t *testing.T) {
	e := New(CodeNotFound, "not found")
	if e.Error() == "" {
		t.Error("expected non-empty error string")
	}
}

func TestSentinelErrors(t *testing.T) {
	if ErrOrderNotFound.Code != CodeNotFound {
		t.Errorf("expected code %d, got %d", CodeNotFound, ErrOrderNotFound.Code)
	}
}
