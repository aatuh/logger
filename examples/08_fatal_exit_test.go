package examples

import (
	"context"
	"testing"

	"github.com/aatuh/logger/v2"
)

// Test_FatalExit demonstrates that FATAL logs and exits.
// Note: This test will actually exit the process, so it's commented out.
// Uncomment to test FATAL behavior manually.
func Test_FatalExit(t *testing.T) {
	ctx := context.Background()
	log := logger.New(ctx)

	// This would normally exit the process
	// log.Fatal("This is a fatal error that should exit the process")

	// For testing purposes, we just verify the logger is created
	log.Info("Logger created successfully")
}
