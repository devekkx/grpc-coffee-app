package server

import (
	"context"
	"fmt"

	pb "github.com/devekkx/grpc-coffee-app/coffeeapp_protos"
)

func (s *CoffeeServer) PlaceOrder(ctx context.Context, order *pb.Order) (*pb.Receipt, error) {
	id := fmt.Sprintf("ORD-%d", len(order.Items))
	total := calculateTotal(order.Items)
	return &pb.Receipt{Id: id, Total: total}, nil
}

func calculateTotal(items []*pb.OrderItem) float64 {
	return float64(len(items)) * 3.50
}
