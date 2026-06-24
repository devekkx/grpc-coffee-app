package main

import (
	"log"
	"net"
	"os"
	"os/signal"
	"syscall"

	pb "github.com/devekkx/grpc-coffee-app/coffeeapp_protos"
	"github.com/devekkx/grpc-coffee-app/internal/config"
	"github.com/devekkx/grpc-coffee-app/internal/server"
	"github.com/devekkx/grpc-coffee-app/internal/store"
	"google.golang.org/grpc"
)

func main() {
	cfg := config.Load()
	lis, err := net.Listen("tcp", ":"+cfg.Port)
	if err != nil {
		log.Fatalf("failed to listen: %v", err)
	}
	s := grpc.NewServer(grpc.UnaryInterceptor(server.LoggingInterceptor))
	memStore := store.NewMemoryStore()
	pb.RegisterCoffeeAppServer(s, server.NewCoffeeServer(memStore))

	quit := make(chan os.Signal, 1)
	signal.Notify(quit, syscall.SIGINT, syscall.SIGTERM)
	go func() {
		<-quit
		log.Println("shutting down gRPC server...")
		s.GracefulStop()
	}()

	log.Printf("gRPC server listening on :%s", cfg.Port)
	if err := s.Serve(lis); err != nil {
		log.Fatalf("failed to serve: %v", err)
	}
}
