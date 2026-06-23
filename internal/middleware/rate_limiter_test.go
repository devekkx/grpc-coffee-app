package middleware

import (
	"context"
	"testing"
	"time"

	"google.golang.org/grpc"
	"google.golang.org/grpc/codes"
	"google.golang.org/grpc/status"
)

func TestRateLimiter_Allow(t *testing.T) {
	rl := NewRateLimiter(3, time.Minute)
	for i := 0; i < 3; i++ {
		if !rl.Allow("test") {
			t.Errorf("expected allow on attempt %d", i+1)
		}
	}
	if rl.Allow("test") {
		t.Error("expected deny after limit reached")
	}
}

func TestRateLimiter_Interceptor_Exceeds(t *testing.T) {
	rl := NewRateLimiter(1, time.Minute)
	info := &grpc.UnaryServerInfo{FullMethod: "/test.Service/Method"}
	noop := func(ctx context.Context, req interface{}) (interface{}, error) { return nil, nil }
	rl.Interceptor(context.Background(), nil, info, noop)
	_, err := rl.Interceptor(context.Background(), nil, info, noop)
	if s, ok := status.FromError(err); !ok || s.Code() != codes.ResourceExhausted {
		t.Errorf("expected ResourceExhausted, got %v", err)
	}
}
