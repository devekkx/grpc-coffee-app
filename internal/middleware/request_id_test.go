package middleware

import (
	"context"
	"testing"

	"google.golang.org/grpc"
)

func TestRequestIDInterceptor_GeneratesID(t *testing.T) {
	called := false
	handler := func(ctx context.Context, req interface{}) (interface{}, error) {
		id, ok := ctx.Value(RequestIDKey).(string)
		if !ok || id == "" {
			t.Error("expected request ID in context")
		}
		called = true
		return nil, nil
	}
	RequestIDInterceptor(context.Background(), nil, &grpc.UnaryServerInfo{}, handler)
	if !called {
		t.Error("handler was not called")
	}
}
