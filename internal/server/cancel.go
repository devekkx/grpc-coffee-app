package server

import (
	"context"

	pb "github.com/devekkx/grpc-coffee-app/coffeeapp_protos"
	"google.golang.org/grpc/codes"
	"google.golang.org/grpc/status"
)

func (s *CoffeeServer) CancelOrder(ctx context.Context, req *pb.CancelOrderRequest) (*pb.CancelOrderResponse, error) {
	if req.OrderId == "" {
		return nil, status.Errorf(codes.InvalidArgument, "order_id is required")
	}
	if err := s.store.Cancel(req.OrderId); err != nil {
		return nil, status.Errorf(codes.NotFound, "order not found: %s", req.OrderId)
	}
	return &pb.CancelOrderResponse{Success: true, Message: "order cancelled successfully"}, nil
}
