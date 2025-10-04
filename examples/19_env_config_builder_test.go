package examples

import (
	"context"
	"os"
	"testing"

	"github.com/aatuh/logger/v2"
)

// Test_EnvConfigBuilder demonstrates building from environment variables.
func Test_EnvConfigBuilder(t *testing.T) {
	_ = os.Setenv("LOG_LEVEL", "DEBUG")
	_ = os.Setenv("LOG_FORMAT", "json")
	_ = os.Setenv("LOG_COMPACT", "true")
	_ = os.Setenv("LOG_COLOR", "false")
	_ = os.Setenv("LOG_ASYNC_BUF", "64")

	ctx := context.Background()
	cb := logger.FromEnv("LOG_")
	cb.WithLevel("LEVEL").WithFormat("FORMAT").WithCompact("COMPACT").WithAnsiCodes("COLOR").WithAsyncBuffer("ASYNC_BUF")
	opts := cb.Build()
	log := logger.New(ctx, logger.WithLevel(opts.LoggingLevel), logger.WithFormatter(opts.Formatter), logger.WithAnsi(opts.AnsiCodes), logger.WithAsyncBuffer(opts.AsyncBuffer))
	log.Debug("env-configured logger")
}
