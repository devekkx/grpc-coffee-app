package metrics

import "testing"

func TestServerMetrics_SuccessRate_AllSuccess(t *testing.T) {
	m := &ServerMetrics{}
	m.RecordRequest()
	m.RecordRequest()
	if rate := m.SuccessRate(); rate != 100.0 {
		t.Errorf("expected 100%%, got %.2f", rate)
	}
}

func TestServerMetrics_SuccessRate_WithFailure(t *testing.T) {
	m := &ServerMetrics{}
	m.RecordRequest()
	m.RecordRequest()
	m.RecordFailure()
	if rate := m.SuccessRate(); rate != 50.0 {
		t.Errorf("expected 50%%, got %.2f", rate)
	}
}

func TestServerMetrics_ActiveStreams(t *testing.T) {
	m := &ServerMetrics{}
	m.IncrementStream()
	m.IncrementStream()
	if m.ActiveStreams != 2 { t.Errorf("expected 2, got %d", m.ActiveStreams) }
	m.DecrementStream()
	if m.ActiveStreams != 1 { t.Errorf("expected 1, got %d", m.ActiveStreams) }
}
