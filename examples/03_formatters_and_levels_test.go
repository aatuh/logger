package examples

import (
	"context"
	"testing"

	"github.com/aatuh/logger/v2"
)

// Test_FormattersAndLevels demonstrates presets and level changes.
func Test_FormattersAndLevels(t *testing.T) {
	ctx := context.Background()
	dev := logger.NewDevelopment(ctx)
	dev.Debug("visible in development")

	// Switch formatter at construction
	jsonCompact := logger.New(ctx, logger.WithFormatter(
		&logger.JSONFormatter{Compact: true}),
	)
	jsonCompact.Info("compact json")

	// Dynamic level change
	jsonCompact.SetLevel(logger.DefaultLogLevelOpts().Debug.Level)
	jsonCompact.Debug("now visible after level change")
}
