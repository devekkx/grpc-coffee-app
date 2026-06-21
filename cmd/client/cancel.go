package main

import (
	"context"
	"log"

	pb "github.com/devekkx/grpc-coffee-app/coffeeapp_protos"
)

func cancelOrder(client pb.CoffeeAppClient, ctx context.Context, orderID string) {
	resp, err := client.CancelOrder(ctx, &pb.CancelOrderRequest{OrderId: orderID})
	if err != nil {
		log.Printf("CancelOrder failed: %v", err)
		return
	}
	log.Printf("Cancel result: success=%v message=%s", resp.Success, resp.Message)
}
