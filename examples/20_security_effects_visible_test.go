package examples

import (
	"context"
	"testing"

	"github.com/aatuh/logger/v2"
)

// Test_SecurityEffectsVisible demonstrates visible security effects.
func Test_SecurityEffectsVisible(t *testing.T) {
	ctx := context.Background()
	log := logger.New(ctx,
		logger.WithSecretScrubber(logger.NewSecretScrubber()),
		logger.WithSizeLimiter(12, 2),
		logger.WithAllowlist("user_id", "action"),
	)
	log.Info("security demo",
		logger.KV("user_id", "u_123"),
		logger.KV("password", "super-secret"),
		logger.KV("action", "login"),
		logger.KV("note", "this should be dropped"),
	)
}
