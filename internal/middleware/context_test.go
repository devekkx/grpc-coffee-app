package middleware

import (
	"context"
	"testing"
)

func TestWithTraceID(t *testing.T) {
	ctx := WithTraceID(context.Background(), "trace-abc")
	id, ok := TraceIDFrom(ctx)
	if !ok {
		t.Fatal("expected trace ID in context")
	}
	if id != "trace-abc" {
		t.Errorf("expected trace-abc, got %s", id)
	}
}

func TestTraceIDFrom_Missing(t *testing.T) {
	_, ok := TraceIDFrom(context.Background())
	if ok {
		t.Error("expected missing trace ID")
	}
}
