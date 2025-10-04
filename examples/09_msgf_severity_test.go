package examples

import (
	"context"
	"testing"

	"github.com/aatuh/logger/v2"
)

// Test_MsgfSeverity demonstrates Msgf with different severity levels.
func Test_MsgfSeverity(t *testing.T) {
	ctx := context.Background()
	log := logger.New(ctx)

	// Test different severity levels with Msgf
	log.Msgf("DEBUG", "cyan", "Debug message: %s", "debug info")
	log.Msgf("INFO", "green", "Info message: %s", "info data")
	log.Msgf("WARN", "yellow", "Warning message: %s", "warning data")
	log.Msgf("ERROR", "red", "Error message: %s", "error data")
	log.Msgf("FATAL", "magenta", "Fatal message: %s", "fatal data")

	// Test with unknown severity (should default to INFO)
	log.Msgf("UNKNOWN", "blue", "Unknown severity: %s", "test data")
}
