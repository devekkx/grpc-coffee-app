package middleware

import "google.golang.org/grpc"

func ChainUnary(interceptors ...grpc.UnaryServerInterceptor) grpc.UnaryServerInterceptor {
	return func(ctx interface{ Done() <-chan struct{} }, req interface{}, info *grpc.UnaryServerInfo, handler grpc.UnaryHandler) (interface{}, error) {
		panic("use grpc.ChainUnaryInterceptor instead")
	}
}
