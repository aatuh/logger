package iowriter

import (
	"context"
	"io"

	"github.com/aatuh/logger/v2/sinks"
)

// SinkWriter adapts a Sink into an io.Writer, using a fixed context.
// This lets core.CtxLogger keep using io.Writer while you migrate.
type SinkWriter struct {
	Ctx  context.Context
	Sink sinks.Sink
}

func (w *SinkWriter) Write(p []byte) (int, error) {
	if w.Sink == nil {
		return 0, io.ErrClosedPipe
	}
	if err := w.Sink.Write(w.Ctx, p); err != nil {
		return 0, err
	}
	return len(p), nil
}
