package server

import (
	"context"

	pb "github.com/devekkx/grpc-coffee-app/coffeeapp_protos"
)

func (s *CoffeeServer) PlaceOrder(ctx context.Context, order *pb.Order) (*pb.Receipt, error) {
	return s.store.Save(order)
}
