package examples

import (
	"context"
	"testing"

	"github.com/aatuh/logger/v2"
)

// Test_StructuredAndChild shows KV fields and child loggers.
func Test_StructuredAndChild(t *testing.T) {
	ctx := context.Background()
	log := logger.New(ctx)
	api := log.With(map[string]any{"service": "orders", "version": "v1"})
	api.Info("order created", logger.KV("order_id", "ord_123"))
	api.Warn("slow handler", logger.KV("latency_ms", 245))
}
