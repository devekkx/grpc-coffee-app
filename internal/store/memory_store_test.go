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
	if receipt.Id == "" { t.Error("expected non-empty ID") }
}

func TestMemoryStore_Cancel(t *testing.T) {
	s := NewMemoryStore()
	receipt, _ := s.Save(newOrder("Bob"))
	if err := s.Cancel(receipt.Id); err != nil { t.Fatalf("cancel failed: %v", err) }
	status, _ := s.GetStatus(receipt.Id)
	if status.Status != "CANCELLED" { t.Errorf("expected CANCELLED, got %s", status.Status) }
}

func TestMemoryStore_Cancel_NotFound(t *testing.T) {
	s := NewMemoryStore()
	if err := s.Cancel("ORD-9999"); err == nil { t.Error("expected error") }
}

func TestMemoryStore_List_All(t *testing.T) {
	s := NewMemoryStore()
	s.Save(newOrder("Alice"))
	s.Save(newOrder("Bob"))
	receipts, _, err := s.List("", 10, "")
	if err != nil { t.Fatalf("list failed: %v", err) }
	if len(receipts) < 2 { t.Errorf("expected at least 2, got %d", len(receipts)) }
}

func TestMemoryStore_List_ByCustomer(t *testing.T) {
	s := NewMemoryStore()
	s.Save(newOrder("Alice"))
	s.Save(newOrder("Alice"))
	s.Save(newOrder("Bob"))
	receipts, _, err := s.List("Alice", 10, "")
	if err != nil { t.Fatalf("list failed: %v", err) }
	if len(receipts) != 2 { t.Errorf("expected 2, got %d", len(receipts)) }
}

func TestMemoryStore_ConcurrentSave(t *testing.T) {
	s := NewMemoryStore()
	var wg sync.WaitGroup
	for i := 0; i < 20; i++ {
		wg.Add(1)
		go func() { defer wg.Done(); s.Save(newOrder("concurrent")) }()
	}
	wg.Wait()
}
