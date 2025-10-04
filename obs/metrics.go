package obs

import (
	"sync"
	"sync/atomic"
	"time"
)

// Metrics provides observability metrics for the logger
type Metrics struct {
	// Counters
	logsEmitted   map[string]int64
	queueDepth    int64
	sinkLatency   time.Duration
	lastSinkError error
	lastErrorTime time.Time

	// Mutex for thread safety
	mu sync.RWMutex
}

func NewMetrics() *Metrics {
	return &Metrics{
		logsEmitted: make(map[string]int64),
	}
}

func (m *Metrics) GetMetrics() *Metrics {
	m.mu.RLock()
	defer m.mu.RUnlock()

	// Create a copy of the metrics
	copy := &Metrics{
		logsEmitted:   make(map[string]int64),
		queueDepth:    atomic.LoadInt64(&m.queueDepth),
		sinkLatency:   m.sinkLatency,
		lastSinkError: m.lastSinkError,
		lastErrorTime: m.lastErrorTime,
	}

	// Copy the logsEmitted map
	for level, count := range m.logsEmitted {
		copy.logsEmitted[level] = count
	}

	return copy
}

func (m *Metrics) IncrementLogsEmitted(level string) {
	m.mu.Lock()
	defer m.mu.Unlock()
	m.logsEmitted[level]++
}

func (m *Metrics) SetQueueDepth(depth int64) {
	atomic.StoreInt64(&m.queueDepth, depth)
}

func (m *Metrics) SetSinkLatency(latency time.Duration) {
	m.mu.Lock()
	defer m.mu.Unlock()
	m.sinkLatency = latency
}

func (m *Metrics) SetLastSinkError(err error) {
	m.mu.Lock()
	defer m.mu.Unlock()
	m.lastSinkError = err
	if err != nil {
		m.lastErrorTime = time.Now()
	}
}

func (m *Metrics) GetLogsEmitted() map[string]int64 {
	m.mu.RLock()
	defer m.mu.RUnlock()

	result := make(map[string]int64)
	for level, count := range m.logsEmitted {
		result[level] = count
	}
	return result
}

func (m *Metrics) GetQueueDepth() int64 {
	return atomic.LoadInt64(&m.queueDepth)
}

func (m *Metrics) GetSinkLatency() time.Duration {
	m.mu.RLock()
	defer m.mu.RUnlock()
	return m.sinkLatency
}

func (m *Metrics) GetLastSinkError() error {
	m.mu.RLock()
	defer m.mu.RUnlock()
	return m.lastSinkError
}

func (m *Metrics) GetLastErrorTime() time.Time {
	m.mu.RLock()
	defer m.mu.RUnlock()
	return m.lastErrorTime
}
