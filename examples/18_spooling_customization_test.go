package examples

import (
	"context"
	"testing"

	"github.com/aatuh/logger/v2"
)

// Test_SpoolingCustomization demonstrates spooling configuration.
func Test_SpoolingCustomization(t *testing.T) {
	ctx := context.Background()
	http := logger.NewHTTPSink("https://logs.invalid.local/api/logs", nil)
	cb := logger.NewCircuitBreakerSink(http, 3, 0)
	spoolOut, _ := logger.NewSpoolSink(cb, "/tmp/logger_spool_out.log")
	spoolErr, _ := logger.NewSpoolSink(cb, "/tmp/logger_spool_err.log")
	log := logger.New(ctx, logger.WithStdSinks(spoolOut, spoolErr))
	log.Info("spooling demo")
}
