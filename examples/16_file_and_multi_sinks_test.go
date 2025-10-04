package examples

import (
	"context"
	"testing"

	"github.com/aatuh/logger/v2"
)

// Test_FileAndMultiSinks demonstrates combining sinks.
func Test_FileAndMultiSinks(t *testing.T) {
	ctx := context.Background()
	// Use spooling sinks for both stdout and stderr paths
	http := logger.NewHTTPSink("https://logs.invalid.local/api/logs", nil)
	cb := logger.NewCircuitBreakerSink(http, 3, 0)
	spoolOut, _ := logger.NewSpoolSink(cb, "/tmp/logger_multi_out.spool")
	spoolErr, _ := logger.NewSpoolSink(cb, "/tmp/logger_multi_err.spool")
	log := logger.New(ctx, logger.WithStdSinks(spoolOut, spoolErr))
	log.Info("multi sink via spooling", logger.KV("k", "v"))
}
