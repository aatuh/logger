package examples

import (
	"context"
	"testing"

	"github.com/aatuh/logger/v2"
)

// Test_SmartConfigAndPresets demonstrates the smart builder and presets.
func Test_SmartConfigAndPresets(t *testing.T) {
	ctx := context.Background()
	smart := logger.NewSmart(ctx, func(context.Context) *logger.ExtraData { return nil })
	smart.Info("smart logger ready")

	logger.NewProduction(ctx).Info("prod ready")
	logger.NewDevelopment(ctx).Debug("dev ready")
	logger.NewTest(ctx).Info("test ready")
}
