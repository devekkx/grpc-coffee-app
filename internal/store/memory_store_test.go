package store

import (
	"testing"

	pb "github.com/devekkx/grpc-coffee-app/coffeeapp_protos"
)

func TestMemoryStore_Save(t *testing.T) {
	s := NewMemoryStore()
	order := &pb.Order{CustomerName: "Alice", Items: []*pb.OrderItem{{ItemId: "1", Quantity: 1}}}
	receipt, err := s.Save(order)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if receipt.Id == "" {
		t.Error("expected non-empty receipt ID")
	}
	if receipt.Total <= 0 {
		t.Error("expected positive total")
	}
}
