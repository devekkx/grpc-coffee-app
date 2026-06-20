package store

import pb "github.com/devekkx/grpc-coffee-app/coffeeapp_protos"

type OrderStore interface {
	Save(order *pb.Order) (*pb.Receipt, error)
	GetStatus(orderID string) (*pb.OrderStatus, error)
	Cancel(orderID string) error
	List(customerName string, pageSize int, pageToken string) ([]*pb.Receipt, string, error)
}
