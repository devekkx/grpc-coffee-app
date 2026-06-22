package store

import (
	"sync"
	"testing"

	pb "github.com/devekkx/grpc-coffee-app/coffeeapp_protos"
)

func newOrder(name string) *pb.Order {
	return &pb.Order{CustomerName: name, Items: []*pb.OrderItem{{ItemId: "1", Quantity: 1}}}
}

func TestMemoryStore_Save(t *testing.T) {
	s := NewMemoryStore()
	receipt, err := s.Save(newOrder("Alice"))
	if err != nil { t.Fatalf("unexpected error: %v", err) }
	if receipt.Id == "" { t.Error("expected non-empty receipt ID") }
	if receipt.Total <= 0 { t.Error("expected positive total") }
}

func TestMemoryStore_GetStatus_Found(t *testing.T) {
	s := NewMemoryStore()
	receipt, _ := s.Save(newOrder("Bob"))
	status, err := s.GetStatus(receipt.Id)
	if err != nil { t.Fatalf("unexpected error: %v", err) }
	if status.OrderId != receipt.Id { t.Errorf("order ID mismatch") }
}

func TestMemoryStore_GetStatus_NotFound(t *testing.T) {
	s := NewMemoryStore()
	_, err := s.GetStatus("ORD-9999")
	if err == nil { t.Error("expected error for unknown order ID") }
}

func TestMemoryStore_ConcurrentSave(t *testing.T) {
	s := NewMemoryStore()
	var wg sync.WaitGroup
	for i := 0; i < 20; i++ {
		wg.Add(1)
		go func() {
			defer wg.Done()
			s.Save(newOrder("concurrent"))
		}()
	}
	wg.Wait()
}
