package id

import (
	"strings"
	"testing"
)

func TestNewOrderID_Sequential(t *testing.T) {
	id1 := NewOrderID()
	id2 := NewOrderID()
	if id1 == id2 {
		t.Error("expected different sequential IDs")
	}
	if !strings.HasPrefix(id1, "ORD-") {
		t.Errorf("expected ORD- prefix, got %s", id1)
	}
}

func TestNewRandomID(t *testing.T) {
	id := NewRandomID("TEST")
	if !strings.HasPrefix(id, "TEST-") {
		t.Errorf("expected TEST- prefix, got %s", id)
	}
}
