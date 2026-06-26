// Package main demonstrates server-streaming GetMenu usage.
package main

import (
	"context"
	"fmt"
	"io"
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
	ctx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
	defer cancel()

	stream, err := client.GetMenu(ctx, &pb.MenuRequest{Category: "coffee"})
	if err != nil {
		log.Fatalf("GetMenu failed: %v", err)
	}
	for {
		menu, err := stream.Recv()
		if err == io.EOF {
			break
		}
		if err != nil {
			log.Fatalf("stream error: %v", err)
		}
		for _, item := range menu.Items {
			fmt.Printf("  [%s] %-20s $%.2f\n", item.Id, item.Name, item.Price)
		}
	}
}
