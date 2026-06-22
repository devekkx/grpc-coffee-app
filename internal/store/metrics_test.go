package store

import "testing"

func TestStoreMetrics_AtomicIncrement(t *testing.T) {
	m := &StoreMetrics{}
	m.RecordSave()
	m.RecordSave()
	m.RecordCancel()
	if m.Saves != 2 {
		t.Errorf("expected 2 saves, got %d", m.Saves)
	}
	if m.Cancels != 1 {
		t.Errorf("expected 1 cancel, got %d", m.Cancels)
	}
}
