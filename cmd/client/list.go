package main

import (
	"context"
	"log"

	pb "github.com/devekkx/grpc-coffee-app/coffeeapp_protos"
)

func listOrders(client pb.CoffeeAppClient, ctx context.Context, customerName string) {
	var pageToken string
	for {
		resp, err := client.ListOrders(ctx, &pb.ListOrdersRequest{
			CustomerName: customerName,
			PageSize:     5,
			PageToken:    pageToken,
		})
		if err != nil {
			log.Printf("ListOrders failed: %v", err)
			return
		}
		for _, r := range resp.Orders {
			log.Printf("  Order %s: $%.2f", r.Id, r.Total)
		}
		if resp.NextPageToken == "" {
			break
		}
		pageToken = resp.NextPageToken
	}
}
