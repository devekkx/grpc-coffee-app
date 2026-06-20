package store

import (
	"testing"

	pb "github.com/devekkx/grpc-coffee-app/coffeeapp_protos"
)

func TestMemoryMenuStore_GetItems_All(t *testing.T) {
	s := NewMemoryMenuStore()
	items, err := s.GetItems("")
	if err != nil { t.Fatalf("unexpected error: %v", err) }
	if len(items) == 0 { t.Error("expected seeded items") }
}

func TestMemoryMenuStore_GetItems_ByCategory(t *testing.T) {
	s := NewMemoryMenuStore()
	items, err := s.GetItems("coffee")
	if err != nil { t.Fatalf("unexpected error: %v", err) }
	for _, item := range items {
		if item.Category != "coffee" { t.Errorf("unexpected category %s", item.Category) }
	}
}

func TestMemoryMenuStore_GetItemByID(t *testing.T) {
	s := NewMemoryMenuStore()
	item, err := s.GetItemByID("1")
	if err != nil { t.Fatalf("unexpected error: %v", err) }
	if item.Id != "1" { t.Errorf("expected ID 1, got %s", item.Id) }
}

func TestMemoryMenuStore_AddItem(t *testing.T) {
	s := NewMemoryMenuStore()
	newItem := &pb.Item{Id: "99", Name: "Chai Latte", Price: 3.50, Category: "coffee", Available: true}
	if err := s.AddItem(newItem); err != nil { t.Fatalf("add failed: %v", err) }
	got, err := s.GetItemByID("99")
	if err != nil { t.Fatalf("get after add failed: %v", err) }
	if got.Name != "Chai Latte" { t.Errorf("expected Chai Latte, got %s", got.Name) }
}
