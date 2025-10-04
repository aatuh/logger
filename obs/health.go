package obs

import (
	"sync"
	"time"
)

// Health provides health check functionality for the logger
type Health struct {
	metrics   *Metrics
	lastCheck time.Time
	healthy   bool
	mu        sync.RWMutex
}

func NewHealth(metrics *Metrics) *Health {
	return &Health{
		metrics:   metrics,
		healthy:   true,
		lastCheck: time.Now(),
	}
}

func (h *Health) IsHealthy() bool {
	h.mu.RLock()
	defer h.mu.RUnlock()
	return h.healthy
}

func (h *Health) CheckHealth() HealthStatus {
	h.mu.Lock()
	defer h.mu.Unlock()

	h.lastCheck = time.Now()

	// Check queue depth
	queueDepth := h.metrics.GetQueueDepth()
	if queueDepth > 1000 { // Threshold for unhealthy queue depth
		h.healthy = false
		return HealthStatus{
			Healthy:    false,
			QueueDepth: queueDepth,
			LastError:  h.metrics.GetLastSinkError(),
			LastCheck:  h.lastCheck,
			Reason:     "queue depth too high",
		}
	}

	// Check for recent sink errors
	lastError := h.metrics.GetLastSinkError()
	lastErrorTime := h.metrics.GetLastErrorTime()
	if lastError != nil && time.Since(lastErrorTime) < 5*time.Minute {
		h.healthy = false
		return HealthStatus{
			Healthy:    false,
			QueueDepth: queueDepth,
			LastError:  lastError,
			LastCheck:  h.lastCheck,
			Reason:     "recent sink error",
		}
	}

	// All checks passed
	h.healthy = true
	return HealthStatus{
		Healthy:    true,
		QueueDepth: queueDepth,
		LastError:  lastError,
		LastCheck:  h.lastCheck,
		Reason:     "all checks passed",
	}
}

func (h *Health) GetLastCheck() time.Time {
	h.mu.RLock()
	defer h.mu.RUnlock()
	return h.lastCheck
}

// HealthStatus represents the current health status
type HealthStatus struct {
	Healthy    bool
	QueueDepth int64
	LastError  error
	LastCheck  time.Time
	Reason     string
}
