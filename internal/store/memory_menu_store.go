package store

import (
	"fmt"
	"sync"

	pb "github.com/devekkx/grpc-coffee-app/coffeeapp_protos"
)

type MemoryMenuStore struct {
	mu    sync.RWMutex
	items map[string]*pb.Item
}

func NewMemoryMenuStore() *MemoryMenuStore {
	s := &MemoryMenuStore{items: make(map[string]*pb.Item)}
	s.seed()
	return s
}

func (m *MemoryMenuStore) seed() {
	defaults := []*pb.Item{
		{Id: "1", Name: "Espresso", Price: 2.50, Category: "coffee", Available: true},
		{Id: "2", Name: "Latte", Price: 4.00, Category: "coffee", Available: true},
		{Id: "3", Name: "Cappuccino", Price: 3.75, Category: "coffee", Available: true},
		{Id: "4", Name: "Croissant", Price: 3.00, Category: "food", Available: true},
		{Id: "5", Name: "Muffin", Price: 2.75, Category: "food", Available: true},
	}
	for _, item := range defaults {
		m.items[item.Id] = item
	}
}

func (m *MemoryMenuStore) GetItems(category string) ([]*pb.Item, error) {
	m.mu.RLock()
	defer m.mu.RUnlock()
	var result []*pb.Item
	for _, item := range m.items {
		if category == "" || item.Category == category {
			result = append(result, item)
		}
	}
	return result, nil
}

func (m *MemoryMenuStore) GetItemByID(id string) (*pb.Item, error) {
	m.mu.RLock()
	defer m.mu.RUnlock()
	item, ok := m.items[id]
	if !ok {
		return nil, fmt.Errorf("item %s not found", id)
	}
	return item, nil
}

func (m *MemoryMenuStore) AddItem(item *pb.Item) error {
	m.mu.Lock()
	defer m.mu.Unlock()
	m.items[item.Id] = item
	return nil
}
