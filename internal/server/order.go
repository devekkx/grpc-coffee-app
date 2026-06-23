package server

import (
	"context"

	pb "github.com/devekkx/grpc-coffee-app/coffeeapp_protos"
	"google.golang.org/grpc/codes"
	"google.golang.org/grpc/status"
)

func (s *CoffeeServer) PlaceOrder(ctx context.Context, order *pb.Order) (*pb.Receipt, error) {
	if err := validateOrder(order); err != nil {
		return nil, status.Errorf(codes.InvalidArgument, err.Error())
	}
	return s.store.Save(order)
}
