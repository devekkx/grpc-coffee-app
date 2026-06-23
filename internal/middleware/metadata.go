package middleware

import (
	"context"

	"google.golang.org/grpc"
	"google.golang.org/grpc/metadata"
)

const (
	HeaderRequestID = "x-request-id"
	HeaderUserAgent = "x-user-agent"
)

func MetadataInterceptor(ctx context.Context, req interface{}, info *grpc.UnaryServerInfo, handler grpc.UnaryHandler) (interface{}, error) {
	md, ok := metadata.FromIncomingContext(ctx)
	if !ok {
		md = metadata.New(nil)
	}
	if id := md.Get(HeaderRequestID); len(id) == 0 {
		md.Set(HeaderRequestID, newRequestID())
	}
	ctx = metadata.NewIncomingContext(ctx, md)
	return handler(ctx, req)
}
