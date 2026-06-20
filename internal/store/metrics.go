package store

import "sync/atomic"

type StoreMetrics struct {
	Saves      uint64
	Cancels    uint64
	Lookups    uint64
	NotFounds  uint64
}

func (m *StoreMetrics) RecordSave()      { atomic.AddUint64(&m.Saves, 1) }
func (m *StoreMetrics) RecordCancel()    { atomic.AddUint64(&m.Cancels, 1) }
func (m *StoreMetrics) RecordLookup()   { atomic.AddUint64(&m.Lookups, 1) }
func (m *StoreMetrics) RecordNotFound() { atomic.AddUint64(&m.NotFounds, 1) }
