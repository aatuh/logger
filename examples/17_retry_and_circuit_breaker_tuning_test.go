package examples

import (
	"context"
	"testing"
	"time"

	"github.com/aatuh/logger/v2"
)

// Test_RetryAndCircuitBreakerTuning demonstrates tuning reliability knobs.
func Test_RetryAndCircuitBreakerTuning(t *testing.T) {
	ctx := context.Background()
	httpSink := logger.NewHTTPSink("https://logs.invalid.local/api/logs", nil)
	retry := logger.NewRetrySink(httpSink, 2, 50*time.Millisecond)
	cb := logger.NewCircuitBreakerSink(retry, 2, 1*time.Second)
	log := logger.New(ctx, logger.WithStdSinks(cb, cb))
	log.Info("tuned reliability", logger.KV("note", "may fail in tests"))
}
