// Package main demonstrates basic gRPC CoffeeApp client usage.
package main

import (
	"context"
	"log"
	"time"

	pb "github.com/devekkx/grpc-coffee-app/coffeeapp_protos"
	"google.golang.org/grpc"
	"google.golang.org/grpc/credentials/insecure"
)

func main() {
	conn, err := grpc.Dial("localhost:50051", grpc.WithTransportCredentials(insecure.NewCredentials()))
	if err != nil {
		log.Fatalf("connection failed: %v", err)
	}
	defer conn.Close()

	client := pb.NewCoffeeAppClient(conn)
	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()

	receipt, err := client.PlaceOrder(ctx, &pb.Order{
		CustomerName: "Alice",
		Items:        []*pb.OrderItem{{ItemId: "1", Quantity: 1}},
	})
	if err != nil {
		log.Fatalf("PlaceOrder failed: %v", err)
	}
	log.Printf("Order placed: %s ($%.2f)", receipt.Id, receipt.Total)
}
