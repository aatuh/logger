package examples

import (
	"context"
	"testing"

	"github.com/aatuh/logger/v2"
)

// Test_AsyncCloseAndFlush demonstrates Close draining async buffer.
func Test_AsyncCloseAndFlush(t *testing.T) {
	ctx := context.Background()
	log := logger.New(ctx, logger.WithAsyncBuffer(64))
	for i := 0; i < 20; i++ {
		log.Info("flush demo", logger.KV("i", i))
	}
	// Close should drain without sleeps
	log.Close()
}
