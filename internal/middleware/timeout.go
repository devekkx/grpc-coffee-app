package middleware

import (
	"context"
	"time"

	"google.golang.org/grpc"
	"google.golang.org/grpc/codes"
	"google.golang.org/grpc/status"
)

func TimeoutInterceptor(timeout time.Duration) grpc.UnaryServerInterceptor {
	return func(ctx context.Context, req interface{}, info *grpc.UnaryServerInfo, handler grpc.UnaryHandler) (interface{}, error) {
		ctx, cancel := context.WithTimeout(ctx, timeout)
		defer cancel()
		ch := make(chan struct{ res interface{}; err error }, 1)
		go func() {
			res, err := handler(ctx, req)
			ch <- struct{ res interface{}; err error }{res, err}
		}()
		select {
		case result := <-ch:
			return result.res, result.err
		case <-ctx.Done():
			return nil, status.Errorf(codes.DeadlineExceeded, "request timed out after %s", timeout)
		}
	}
}
