package id

import (
	"crypto/rand"
	"encoding/hex"
	"fmt"
	"sync/atomic"
)

var counter uint64

func NewOrderID() string {
	atomic.AddUint64(&counter, 1)
	return fmt.Sprintf("ORD-%06d", counter)
}

func NewRandomID(prefix string) string {
	b := make([]byte, 8)
	rand.Read(b)
	return fmt.Sprintf("%s-%s", prefix, hex.EncodeToString(b))
}
