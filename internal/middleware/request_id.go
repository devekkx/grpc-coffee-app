package middleware

import (
	"context"
	"crypto/rand"
	"encoding/hex"

	"google.golang.org/grpc"
	"google.golang.org/grpc/metadata"
)

type contextKey string

const RequestIDKey contextKey = "request-id"

func newRequestID() string {
	b := make([]byte, 8)
	rand.Read(b)
	return hex.EncodeToString(b)
}

func RequestIDInterceptor(ctx context.Context, req interface{}, info *grpc.UnaryServerInfo, handler grpc.UnaryHandler) (interface{}, error) {
	md, _ := metadata.FromIncomingContext(ctx)
	ids := md.Get("x-request-id")
	var reqID string
	if len(ids) > 0 {
		reqID = ids[0]
	} else {
		reqID = newRequestID()
	}
	ctx = context.WithValue(ctx, RequestIDKey, reqID)
	return handler(ctx, req)
}
