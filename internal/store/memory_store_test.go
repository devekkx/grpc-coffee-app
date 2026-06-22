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

func TestMemoryStore_GetStatus_Found(t *testing.T) {
	s := NewMemoryStore()
	order := &pb.Order{CustomerName: "Bob", Items: []*pb.OrderItem{{ItemId: "2", Quantity: 2}}}
	receipt, _ := s.Save(order)
	status, err := s.GetStatus(receipt.Id)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if status.OrderId != receipt.Id {
		t.Errorf("expected order ID %s, got %s", receipt.Id, status.OrderId)
	}
}

func TestMemoryStore_GetStatus_NotFound(t *testing.T) {
	s := NewMemoryStore()
	_, err := s.GetStatus("ORD-9999")
	if err == nil {
		t.Error("expected error for unknown order ID")
	}
}
