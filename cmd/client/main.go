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
		log.Fatalf("did not connect: %v", err)
	}
	defer conn.Close()
	client := pb.NewCoffeeAppClient(conn)
	ctx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
	defer cancel()
	log.Println("Connected to coffee server")
	_ = client
	_ = ctx
}

func getMenu(client pb.CoffeeAppClient, ctx context.Context) {
	stream, err := client.GetMenu(ctx, &pb.MenuRequest{Category: "coffee"})
	if err != nil {
		log.Fatalf("GetMenu failed: %v", err)
	}
	for {
		menu, err := stream.Recv()
		if err != nil {
			break
		}
		for _, item := range menu.Items {
			log.Printf("  %s - $%.2f", item.Name, item.Price)
		}
	}
}

func placeOrder(client pb.CoffeeAppClient, ctx context.Context) *pb.Receipt {
	order := &pb.Order{
		CustomerName: "John",
		Items: []*pb.OrderItem{
			{ItemId: "1", Quantity: 2},
			{ItemId: "3", Quantity: 1},
		},
	}
	receipt, err := client.PlaceOrder(ctx, order)
	if err != nil {
		log.Fatalf("PlaceOrder failed: %v", err)
	}
	log.Printf("Order placed: %s (total: $%.2f)", receipt.Id, receipt.Total)
	return receipt
}

func checkOrderStatus(client pb.CoffeeAppClient, ctx context.Context, receipt *pb.Receipt) {
	status, err := client.GetOrderStatus(ctx, receipt)
	if err != nil {
		log.Fatalf("GetOrderStatus failed: %v", err)
	}
	log.Printf("Order %s status: %s - %s", status.OrderId, status.Status, status.Message)
}
