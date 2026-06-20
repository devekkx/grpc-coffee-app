package store

import pb "github.com/devekkx/grpc-coffee-app/coffeeapp_protos"

type OrderStore interface {
	Save(order *pb.Order) (*pb.Receipt, error)
	GetStatus(orderID string) (*pb.OrderStatus, error)
}
