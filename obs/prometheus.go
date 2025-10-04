package obs

import (
	"fmt"
	"sync"
)

// PrometheusExporter provides Prometheus metrics export for the logger
type PrometheusExporter struct {
	metrics *Metrics
	mu      sync.RWMutex
}

func NewPrometheusExporter(metrics *Metrics) *PrometheusExporter {
	return &PrometheusExporter{
		metrics: metrics,
	}
}

func (p *PrometheusExporter) Export() string {
	p.mu.RLock()
	defer p.mu.RUnlock()

	var output string

	// Export logs emitted counters
	logsEmitted := p.metrics.GetLogsEmitted()
	for level, count := range logsEmitted {
		output += fmt.Sprintf("# HELP logger_logs_emitted_total Total number of logs emitted by level\n")
		output += fmt.Sprintf("# TYPE logger_logs_emitted_total counter\n")
		output += fmt.Sprintf("logger_logs_emitted_total{level=\"%s\"} %d\n", level, count)
	}

	// Export queue depth gauge
	queueDepth := p.metrics.GetQueueDepth()
	output += fmt.Sprintf("# HELP logger_queue_depth Current depth of the log queue\n")
	output += fmt.Sprintf("# TYPE logger_queue_depth gauge\n")
	output += fmt.Sprintf("logger_queue_depth %d\n", queueDepth)

	// Export sink latency histogram
	sinkLatency := p.metrics.GetSinkLatency()
	output += fmt.Sprintf("# HELP logger_sink_latency_seconds Latency of sink operations\n")
	output += fmt.Sprintf("# TYPE logger_sink_latency_seconds histogram\n")
	output += fmt.Sprintf("logger_sink_latency_seconds %f\n", sinkLatency.Seconds())

	// Export last error time
	lastErrorTime := p.metrics.GetLastErrorTime()
	if !lastErrorTime.IsZero() {
		output += fmt.Sprintf("# HELP logger_last_error_timestamp_seconds Timestamp of the last sink error\n")
		output += fmt.Sprintf("# TYPE logger_last_error_timestamp_seconds gauge\n")
		output += fmt.Sprintf("logger_last_error_timestamp_seconds %d\n", lastErrorTime.Unix())
	}

	return output
}

func (p *PrometheusExporter) GetMetrics() map[string]interface{} {
	p.mu.RLock()
	defer p.mu.RUnlock()

	return map[string]interface{}{
		"logs_emitted":    p.metrics.GetLogsEmitted(),
		"queue_depth":     p.metrics.GetQueueDepth(),
		"sink_latency":    p.metrics.GetSinkLatency().String(),
		"last_error":      p.metrics.GetLastSinkError(),
		"last_error_time": p.metrics.GetLastErrorTime(),
	}
}
