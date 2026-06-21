package main

import (
	"context"
	"log"
	"time"

	"google.golang.org/grpc"
	"google.golang.org/grpc/codes"
	"google.golang.org/grpc/status"
)

func withRetry(maxAttempts int, fn func() error) error {
	var err error
	for i := 0; i < maxAttempts; i++ {
		err = fn()
		if err == nil {
			return nil
		}
		if s, ok := status.FromError(err); ok {
			if s.Code() == codes.InvalidArgument || s.Code() == codes.NotFound {
				return err
			}
		}
		wait := time.Duration(i+1) * 500 * time.Millisecond
		log.Printf("attempt %d failed, retrying in %s: %v", i+1, wait, err)
		time.Sleep(wait)
	}
	return err
}

func retryInterceptor(ctx context.Context, method string, req, reply interface{}, cc *grpc.ClientConn, invoker grpc.UnaryInvoker, opts ...grpc.CallOption) error {
	return withRetry(3, func() error {
		return invoker(ctx, method, req, reply, cc, opts...)
	})
}
