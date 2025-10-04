package examples

import (
	"context"
	"testing"

	"github.com/aatuh/logger/v2"
)

// Test_BasicLogging demonstrates the simplest usage with defaults.
func Test_BasicLogging(t *testing.T) {
	ctx := context.Background()
	log := logger.New(ctx)
	log.Info("hello world", logger.KV("component", "examples"))
	log.Debug("debug invisible by default")
}
