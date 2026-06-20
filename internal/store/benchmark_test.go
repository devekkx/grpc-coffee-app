package store

import (
	"testing"
)

func BenchmarkMemoryStore_Save(b *testing.B) {
	s := NewMemoryStore()
	order := newOrder("bench-user")
	b.ResetTimer()
	for i := 0; i < b.N; i++ {
		s.Save(order)
	}
}

func BenchmarkMemoryStore_GetStatus(b *testing.B) {
	s := NewMemoryStore()
	receipt, _ := s.Save(newOrder("bench-user"))
	b.ResetTimer()
	for i := 0; i < b.N; i++ {
		s.GetStatus(receipt.Id)
	}
}
