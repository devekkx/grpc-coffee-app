package store

import (
	"fmt"
	"sync"

	"github.com/devekkx/grpc-coffee-app/internal/pagination"
	pb "github.com/devekkx/grpc-coffee-app/coffeeapp_protos"
)

type orderRecord struct {
	order     *pb.Order
	receipt   *pb.Receipt
	cancelled bool
}

type MemoryStore struct {
	mu      sync.RWMutex
	orders  map[string]*orderRecord
	counter int
}

func NewMemoryStore() *MemoryStore {
	return &MemoryStore{orders: make(map[string]*orderRecord)}
}

func (m *MemoryStore) Save(order *pb.Order) (*pb.Receipt, error) {
	m.mu.Lock()
	defer m.mu.Unlock()
	m.counter++
	id := fmt.Sprintf("ORD-%04d", m.counter)
	receipt := &pb.Receipt{Id: id, Total: float64(len(order.Items)) * 3.50}
	m.orders[id] = &orderRecord{order: order, receipt: receipt}
	return receipt, nil
}

func (m *MemoryStore) GetStatus(orderID string) (*pb.OrderStatus, error) {
	m.mu.RLock()
	defer m.mu.RUnlock()
	rec, ok := m.orders[orderID]
	if !ok {
		return nil, fmt.Errorf("order %s not found", orderID)
	}
	s := "PREPARING"
	if rec.cancelled {
		s = "CANCELLED"
	}
	return &pb.OrderStatus{OrderId: orderID, Status: s, Message: "Your order is " + s}, nil
}

func (m *MemoryStore) Cancel(orderID string) error {
	m.mu.Lock()
	defer m.mu.Unlock()
	rec, ok := m.orders[orderID]
	if !ok {
		return fmt.Errorf("order %s not found", orderID)
	}
	rec.cancelled = true
	return nil
}

func (m *MemoryStore) List(customerName string, pageSize int, pageToken string) ([]*pb.Receipt, string, error) {
	m.mu.RLock()
	defer m.mu.RUnlock()
	var all []*pb.Receipt
	for _, rec := range m.orders {
		if customerName == "" || rec.order.CustomerName == customerName {
			all = append(all, rec.receipt)
		}
	}
	if pageSize <= 0 {
		pageSize = 10
	}
	offset := 0
	if pageToken != "" {
		tok, err := pagination.Decode(pageToken)
		if err == nil {
			offset = tok.Offset
		}
	}
	end := offset + pageSize
	if end > len(all) {
		end = len(all)
	}
	page := all[offset:end]
	nextToken := ""
	if end < len(all) {
		nextToken = pagination.Encode(end)
	}
	return page, nextToken, nil
}
