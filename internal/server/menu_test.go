package server

import (
	"testing"

	pb "github.com/devekkx/grpc-coffee-app/coffeeapp_protos"
)

func TestGetMenuItems_NoFilter(t *testing.T) {
	batches := getMenuItems("")
	if len(batches) == 0 {
		t.Fatal("expected menu items, got none")
	}
	if len(batches[0]) == 0 {
		t.Fatal("expected at least one item in first batch")
	}
}

func TestGetMenuItems_WithCategory(t *testing.T) {
	batches := getMenuItems("coffee")
	for _, batch := range batches {
		for _, item := range batch {
			if item.Category != "coffee" {
				t.Errorf("expected category coffee, got %s", item.Category)
			}
		}
	}
}

var _ pb.CoffeeApp_GetMenuServer = nil
