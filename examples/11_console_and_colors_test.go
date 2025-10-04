package examples

import (
	"context"
	"os"
	"testing"

	"github.com/aatuh/logger/v2"
)

// Test_ConsoleAndColors demonstrates ConsoleFormatter and ANSI behavior.
func Test_ConsoleAndColors(t *testing.T) {
	ctx := context.Background()

	// Force-disable colors via NO_COLOR to show behavior deterministically
	_ = os.Setenv("NO_COLOR", "1")
	log := logger.New(ctx, logger.WithFormatter(&logger.ConsoleFormatter{}), logger.WithAnsi(true))
	log.Info("console no color")

	// Re-enable colors (may not render in CI)
	_ = os.Unsetenv("NO_COLOR")
	logColor := logger.New(ctx, logger.WithFormatter(&logger.ConsoleFormatter{}), logger.WithAnsi(true))
	logColor.Info("console with color (if TTY)")
}
