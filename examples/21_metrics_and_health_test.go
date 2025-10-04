package examples

import (
	"context"
	"testing"

	"github.com/aatuh/logger/v2"
)

// Test_MetricsAndHealth demonstrates metrics and health usage.
func Test_MetricsAndHealth(t *testing.T) {
	ctx := context.Background()
	m := logger.NewMetrics()
	log := logger.New(ctx, logger.WithMetrics(m))
	log.Info("metrics demo")

	h := logger.NewHealth(m)
	_ = h.IsHealthy()
}
