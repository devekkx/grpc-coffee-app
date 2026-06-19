package middleware

import (
	"log"
	"time"

	"google.golang.org/grpc"
)

func StreamLoggingInterceptor(srv interface{}, ss grpc.ServerStream, info *grpc.StreamServerInfo, handler grpc.StreamHandler) error {
	start := time.Now()
	err := handler(srv, ss)
	log.Printf("[STREAM] %s duration=%s err=%v", info.FullMethod, time.Since(start), err)
	return err
}
