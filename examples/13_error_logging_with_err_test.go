package examples

import (
	"context"
	"errors"
	"testing"

	"github.com/aatuh/logger/v2"
)

// Test_ErrorLoggingWithErr demonstrates structured error logging.
func Test_ErrorLoggingWithErr(t *testing.T) {
	ctx := context.Background()
	log := logger.New(ctx)

	err := errors.New("db connection failed")
	log.Err(err).Msg("failed to handle request")
	log.Err(err).Msgf("request %s failed", "req_123")
}
