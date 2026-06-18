package errors

import (
	"context"
	"log"

	"google.golang.org/grpc"
)

func ErrorLoggingInterceptor(ctx context.Context, req interface{}, info *grpc.UnaryServerInfo, handler grpc.UnaryHandler) (interface{}, error) {
	resp, err := handler(ctx, req)
	if err != nil {
		log.Printf("[ERROR] %s: %v", info.FullMethod, err)
	}
	return resp, err
}
