package server

import (
	"testing"

	pb "github.com/devekkx/grpc-coffee-app/coffeeapp_protos"
)

func TestValidateOrder_Valid(t *testing.T) {
	order := &pb.Order{
		CustomerName: "Alice",
		Items:        []*pb.OrderItem{{ItemId: "1", Quantity: 1}},
	}
	if err := validateOrder(order); err != nil {
		t.Errorf("expected valid order, got: %v", err)
	}
}

func TestValidateOrder_NoCustomer(t *testing.T) {
	order := &pb.Order{Items: []*pb.OrderItem{{ItemId: "1", Quantity: 1}}}
	if err := validateOrder(order); err == nil {
		t.Error("expected error for missing customer name")
	}
}

func TestValidateOrder_NoItems(t *testing.T) {
	order := &pb.Order{CustomerName: "Bob"}
	if err := validateOrder(order); err == nil {
		t.Error("expected error for empty item list")
	}
}

func TestValidateOrder_ZeroQuantity(t *testing.T) {
	order := &pb.Order{
		CustomerName: "Carol",
		Items:        []*pb.OrderItem{{ItemId: "2", Quantity: 0}},
	}
	if err := validateOrder(order); err == nil {
		t.Error("expected error for zero quantity")
	}
}
