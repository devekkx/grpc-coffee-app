package id

import "testing"

func BenchmarkNewOrderID(b *testing.B) {
	for i := 0; i < b.N; i++ {
		NewOrderID()
	}
}

func BenchmarkNewRandomID(b *testing.B) {
	for i := 0; i < b.N; i++ {
		NewRandomID("ORD")
	}
}
