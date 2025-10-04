package examples

import (
	"context"
	"testing"

	"github.com/aatuh/logger/v2"
)

// Test_JSONPrettyVsCompact demonstrates JSON compact vs pretty.
func Test_JSONPrettyVsCompact(t *testing.T) {
	ctx := context.Background()
	pretty := logger.New(ctx, logger.WithFormatter(&logger.JSONFormatter{Compact: false}))
	pretty.Info("pretty json")

	compact := logger.New(ctx, logger.WithFormatter(&logger.JSONFormatter{Compact: true}))
	compact.Info("compact json")
}
