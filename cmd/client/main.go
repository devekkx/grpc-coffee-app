package main

import (
	"context"
	"log"

	pb "github.com/devekkx/grpc-coffee-app/coffeeapp_protos"
	"google.golang.org/grpc"
	"google.golang.org/grpc/credentials/insecure"
)

func main() {
	cfg := loadClientConfig()
	conn, err := grpc.Dial(
		cfg.ServerAddr,
		grpc.WithTransportCredentials(insecure.NewCredentials()),
		grpc.WithUnaryInterceptor(retryInterceptor),
		keepAliveOptions(),
	)
	if err != nil {
		log.Fatalf("did not connect: %v", err)
	}
	defer conn.Close()

	client := pb.NewCoffeeAppClient(conn)
	ctx, cancel := context.WithTimeout(context.Background(), cfg.RequestTimeout)
	defer cancel()

	getMenu(client, ctx)
	receipt := placeOrder(client, ctx)
	checkOrderStatus(client, ctx, receipt)
	listOrders(client, ctx, "John")
}

func getMenu(client pb.CoffeeAppClient, ctx context.Context) {
	stream, err := client.GetMenu(ctx, &pb.MenuRequest{Category: "coffee"})
	if err != nil {
		handleClientError("GetMenu", err)
		return
	}
	var items []*pb.Item
	for {
		menu, err := stream.Recv()
		if err != nil {
			break
		}
		items = append(items, menu.Items...)
	}
	printMenu(items)
}

func placeOrder(client pb.CoffeeAppClient, ctx context.Context) *pb.Receipt {
	order := &pb.Order{
		CustomerName: "John",
		Items:        []*pb.OrderItem{{ItemId: "1", Quantity: 2}, {ItemId: "3", Quantity: 1}},
	}
	receipt, err := client.PlaceOrder(ctx, order)
	if err != nil {
		handleClientError("PlaceOrder", err)
	}
	printReceipt(receipt)
	return receipt
}

func checkOrderStatus(client pb.CoffeeAppClient, ctx context.Context, receipt *pb.Receipt) {
	status, err := client.GetOrderStatus(ctx, receipt)
	if err != nil {
		handleClientError("GetOrderStatus", err)
		return
	}
	log.Printf("Order %s: %s - %s", status.OrderId, status.Status, status.Message)
}
