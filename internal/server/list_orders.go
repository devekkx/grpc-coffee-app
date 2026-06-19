package server

import (
	"context"

	pb "github.com/devekkx/grpc-coffee-app/coffeeapp_protos"
)

func (s *CoffeeServer) ListOrders(ctx context.Context, req *pb.ListOrdersRequest) (*pb.ListOrdersResponse, error) {
	receipts, nextToken, err := s.store.List(req.CustomerName, int(req.PageSize), req.PageToken)
	if err != nil {
		return nil, err
	}
	return &pb.ListOrdersResponse{Orders: receipts, NextPageToken: nextToken}, nil
}
