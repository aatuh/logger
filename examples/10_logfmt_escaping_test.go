package examples

import (
	"context"
	"testing"

	"github.com/aatuh/logger/v2"
)

// Test_LogfmtEscaping demonstrates logfmt escaping for keys and values.
func Test_LogfmtEscaping(t *testing.T) {
	ctx := context.Background()

	// Create logger with logfmt formatter
	log := logger.New(ctx, logger.WithFormatter(&logger.LogfmtFormatter{}))

	// Test with problematic keys and values that need escaping
	log.Info("test message", logger.KV("key with spaces", "value with spaces"))
	log.Info("test message", logger.KV("key=with=equals", "value\"with\"quotes"))
	log.Info("test message", logger.KV("normal_key", "normal_value"))
}
