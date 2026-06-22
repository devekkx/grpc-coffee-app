package middleware

import (
	"context"
	"testing"

	"google.golang.org/grpc"
	"google.golang.org/grpc/codes"
	"google.golang.org/grpc/status"
)

func TestRecoveryInterceptor_CatchesPanic(t *testing.T) {
	panicHandler := func(ctx context.Context, req interface{}) (interface{}, error) {
		panic("intentional test panic")
	}
	_, err := RecoveryInterceptor(context.Background(), nil, &grpc.UnaryServerInfo{FullMethod: "test"}, panicHandler)
	if err == nil {
		t.Fatal("expected error from recovered panic")
	}
	if s, ok := status.FromError(err); ok {
		if s.Code() != codes.Internal {
			t.Errorf("expected Internal, got %s", s.Code())
		}
	}
}
