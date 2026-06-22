package store

import "testing"

func BenchmarkMemoryMenuStore_GetItems(b *testing.B) {
	s := NewMemoryMenuStore()
	b.ResetTimer()
	for i := 0; i < b.N; i++ {
		s.GetItems("coffee")
	}
}

func BenchmarkMemoryMenuStore_GetItemByID(b *testing.B) {
	s := NewMemoryMenuStore()
	b.ResetTimer()
	for i := 0; i < b.N; i++ {
		s.GetItemByID("1")
	}
}
