package metrics

import "sync/atomic"

type ServerMetrics struct {
	TotalRequests   uint64
	FailedRequests  uint64
	ActiveStreams    int64
}

func (m *ServerMetrics) RecordRequest()        { atomic.AddUint64(&m.TotalRequests, 1) }
func (m *ServerMetrics) RecordFailure()        { atomic.AddUint64(&m.FailedRequests, 1) }
func (m *ServerMetrics) IncrementStream()      { atomic.AddInt64(&m.ActiveStreams, 1) }
func (m *ServerMetrics) DecrementStream()      { atomic.AddInt64(&m.ActiveStreams, -1) }

func (m *ServerMetrics) SuccessRate() float64 {
	total := atomic.LoadUint64(&m.TotalRequests)
	if total == 0 {
		return 100.0
	}
	failed := atomic.LoadUint64(&m.FailedRequests)
	return float64(total-failed) / float64(total) * 100
}
