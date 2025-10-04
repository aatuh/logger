package examples

import (
	"context"
	"testing"

	"github.com/aatuh/logger/v2"
)

// Test_SecurityTools demonstrates scrubber, size limiter, and allowlist.
func Test_SecurityTools(t *testing.T) {
	ctx := context.Background()
	log := logger.New(ctx,
		logger.WithSecretScrubber(logger.NewSecretScrubber()),
		logger.WithSizeLimiter(10_000, 4),
		logger.WithAllowlist("user_id", "action"),
	)
	log.Info("safe event", logger.KV("user_id", "u_1"), logger.KV("token", "SECRET"))
}
