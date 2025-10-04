package examples

import (
	"context"
	"testing"
	"time"

	"github.com/aatuh/logger/v2"
)

// Test_AsyncAndSinks shows async buffer usage and reliable sink presets.
func Test_AsyncAndSinks(t *testing.T) {
	ctx := context.Background()
	// Use async buffer for throughput
	log := logger.New(ctx, logger.WithAsyncBuffer(128))
	for i := 0; i < 10; i++ {
		log.Info("batch item", logger.KV("i", i))
	}
	// Simulate time for worker to flush
	time.Sleep(10 * time.Millisecond)
}
