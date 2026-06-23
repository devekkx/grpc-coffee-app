package main

import (
	"log"
	"net"

	pb "github.com/devekkx/grpc-coffee-app/coffeeapp_protos"
	"github.com/devekkx/grpc-coffee-app/internal/server"
	"github.com/devekkx/grpc-coffee-app/internal/store"
	"google.golang.org/grpc"
)

func main() {
	lis, err := net.Listen("tcp", ":50051")
	if err != nil {
		log.Fatalf("failed to listen: %v", err)
	}
	s := grpc.NewServer(grpc.UnaryInterceptor(server.LoggingInterceptor))
	memStore := store.NewMemoryStore()
	pb.RegisterCoffeeAppServer(s, server.NewCoffeeServer(memStore))
	log.Println("gRPC server listening on :50051")
	if err := s.Serve(lis); err != nil {
		log.Fatalf("failed to serve: %v", err)
	}
}
