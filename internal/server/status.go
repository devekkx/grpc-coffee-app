package server

import (
	"context"

	pb "github.com/devekkx/grpc-coffee-app/coffeeapp_protos"
)

func (s *CoffeeServer) GetOrderStatus(ctx context.Context, receipt *pb.Receipt) (*pb.OrderStatus, error) {
	return s.store.GetStatus(receipt.Id)
}
