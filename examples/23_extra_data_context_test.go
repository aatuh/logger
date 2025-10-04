package examples

import (
	"context"
	"testing"

	"github.com/aatuh/logger/v2"
)

// Test_ExtraDataContext demonstrates adding ExtraData via NewSmart.
func Test_ExtraDataContext(t *testing.T) {
	ctx := context.Background()
	log := logger.NewSmart(ctx, func(context.Context) *logger.ExtraData {
		return &logger.ExtraData{TraceID: "trace_abc", UserID: "user_789"}
	})
	log.Info("with extra data")
}
