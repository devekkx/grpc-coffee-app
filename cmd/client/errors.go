package main

import (
	"log"
	"os"

	"google.golang.org/grpc/codes"
	"google.golang.org/grpc/status"
)

func handleClientError(op string, err error) {
	if err == nil {
		return
	}
	if s, ok := status.FromError(err); ok {
		switch s.Code() {
		case codes.Unavailable:
			log.Printf("[%s] server unavailable, check connection: %v", op, err)
		case codes.DeadlineExceeded:
			log.Printf("[%s] request timed out: %v", op, err)
		case codes.InvalidArgument:
			log.Printf("[%s] bad request: %v", op, err)
		default:
			log.Printf("[%s] gRPC error %s: %v", op, s.Code(), err)
		}
		os.Exit(1)
	}
	log.Fatalf("[%s] unexpected error: %v", op, err)
}
