package store

import (
	pb "github.com/devekkx/grpc-coffee-app/coffeeapp_protos"
)

type MockOrderStore struct {
	SaveFn      func(order *pb.Order) (*pb.Receipt, error)
	GetStatusFn func(orderID string) (*pb.OrderStatus, error)
	CancelFn    func(orderID string) error
	ListFn      func(name string, size int, token string) ([]*pb.Receipt, string, error)
}

func (m *MockOrderStore) Save(order *pb.Order) (*pb.Receipt, error) {
	return m.SaveFn(order)
}
func (m *MockOrderStore) GetStatus(id string) (*pb.OrderStatus, error) {
	return m.GetStatusFn(id)
}
func (m *MockOrderStore) Cancel(id string) error { return m.CancelFn(id) }
func (m *MockOrderStore) List(n string, s int, t string) ([]*pb.Receipt, string, error) {
	return m.ListFn(n, s, t)
}
