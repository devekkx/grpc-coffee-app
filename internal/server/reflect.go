package server

import (
	"google.golang.org/grpc"
	"google.golang.org/grpc/reflection"
)

func RegisterReflection(s *grpc.Server) {
	reflection.Register(s)
}
