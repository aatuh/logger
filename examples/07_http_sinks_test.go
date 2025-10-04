package examples

import (
	"context"
	"testing"

	"github.com/aatuh/logger/v2"
)

// Test_HTTPSinks demonstrates reliable HTTP sink usage.
func Test_HTTPSinks(t *testing.T) {
	ctx := context.Background()

	// Create reliable HTTP sinks with retry, circuit breaker, and spooling
	httpSinks := logger.ReliableHTTPSinks("https://logs.example.com/api/logs", map[string]string{
		"Authorization": "Bearer token123",
		"Content-Type":  "application/json",
	})

	// Create logger with HTTP sinks
	log := logger.New(ctx, logger.WithStdSinks(httpSinks.Stdout, httpSinks.Stderr))

	// Log messages will be sent to HTTP endpoint with reliability features
	log.Info("HTTP log message", logger.KV("service", "api"))
	log.Warn("Warning message", logger.KV("error_count", 5))
}
