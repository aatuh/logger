package examples

import (
	"context"
	"testing"

	"github.com/aatuh/logger/v2"
)

// Test_ECSAndGCPFormatters demonstrates ECS and GCP formatters.
func Test_ECSAndGCPFormatters(t *testing.T) {
	ctx := context.Background()
	ecs := logger.New(ctx, logger.WithFormatter(&logger.ECSFormatter{}))
	ecs.Info("ecs format", logger.KV("k", "v"))

	gcp := logger.New(ctx, logger.WithFormatter(&logger.GCPFormatter{}))
	gcp.Info("gcp format", logger.KV("k", "v"))
}
