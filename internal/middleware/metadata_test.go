package middleware

import (
	"context"
	"testing"

	"google.golang.org/grpc"
	"google.golang.org/grpc/metadata"
)

func TestMetadataInterceptor_AddsRequestID(t *testing.T) {
	ctx := metadata.NewIncomingContext(context.Background(), metadata.New(nil))
	var captured context.Context
	handler := func(ctx context.Context, req interface{}) (interface{}, error) {
		captured = ctx
		return nil, nil
	}
	MetadataInterceptor(ctx, nil, &grpc.UnaryServerInfo{}, handler)
	md, _ := metadata.FromIncomingContext(captured)
	if ids := md.Get(HeaderRequestID); len(ids) == 0 || ids[0] == "" {
		t.Error("expected x-request-id to be set")
	}
}
