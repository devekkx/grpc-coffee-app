package store

import (
	"fmt"
	"sync"

	pb "github.com/devekkx/grpc-coffee-app/coffeeapp_protos"
)

type MemoryStore struct {
	mu     sync.RWMutex
	orders map[string]*pb.Order
	counter int
}

func NewMemoryStore() *MemoryStore {
	return &MemoryStore{orders: make(map[string]*pb.Order)}
}

func (m *MemoryStore) Save(order *pb.Order) (*pb.Receipt, error) {
	m.mu.Lock()
	defer m.mu.Unlock()
	m.counter++
	id := fmt.Sprintf("ORD-%04d", m.counter)
	m.orders[id] = order
	return &pb.Receipt{Id: id, Total: float64(len(order.Items)) * 3.50}, nil
}

func (m *MemoryStore) GetStatus(orderID string) (*pb.OrderStatus, error) {
	m.mu.RLock()
	defer m.mu.RUnlock()
	if _, ok := m.orders[orderID]; !ok {
		return nil, fmt.Errorf("order %s not found", orderID)
	}
	return &pb.OrderStatus{OrderId: orderID, Status: "PREPARING", Message: "Your order is being prepared"}, nil
}
