package core

import (
	"context"
	"encoding/json"
	"fmt"
	"strings"
	"sync"
	"sync/atomic"
	"time"

	"github.com/aatuh/logger/v2/ansi"
)

// Logger interface for the core package
type Logger interface {
	With(fields map[string]any) Logger
	SetLevel(level LogLevel)
	GetLevel() LogLevel
	Close()

	// Level methods
	Debug(...any)
	Debugf(string, ...any)
	Trace(...any)
	Tracef(string, ...any)
	Info(...any)
	Infof(string, ...any)
	Warn(...any)
	Warnf(string, ...any)
	Error(...any)
	Errorf(string, ...any)
	Fatal(...any)
	Fatalf(string, ...any)

	// Extras
	Msgf(severity LogSeverity, color string, format string, params ...any)
	Err(error) *ErrorLogger
}

// sharedState holds the shared synchronization primitives
type sharedState struct {
	wg      sync.WaitGroup
	once    sync.Once
	ch      chan logEvent
	metrics interface{} // Will be properly typed when we move metrics
}

// logEvent represents a log event to be processed by the worker
type logEvent struct {
	cfg   *LogLevelCfg
	bytes []byte
}

// CtxLogger is a context-aware logger.
type CtxLogger struct {
	ctx    context.Context
	opts   LogOpts
	fields map[string]any // persistent fields for child loggers
	state  *sharedState   // shared state for synchronization
	lvl    atomic.Value   // atomic level for thread-safe updates
}

func NewCtxLogger(ctx context.Context, opts *LogOpts) *CtxLogger {
	return NewCtxLoggerWithMetrics(ctx, opts, nil)
}

// NewCtxLoggerWithMetrics creates a logger with optional metrics
func NewCtxLoggerWithMetrics(ctx context.Context, opts *LogOpts, metrics interface{}) *CtxLogger {
	if opts == nil {
		defaultOpts := DefaultLogOpts()
		opts = &defaultOpts
	}

	// Create shared state
	state := &sharedState{
		metrics: metrics,
	}
	if opts.AsyncBuffer > 0 {
		state.ch = make(chan logEvent, opts.AsyncBuffer)
		state.wg.Add(1)
		go worker(state)
	}

	cl := &CtxLogger{
		ctx:    ctx,
		opts:   *opts,
		fields: make(map[string]any),
		state:  state,
	}

	// Store the initial level atomically
	cl.lvl.Store(opts.LoggingLevel)

	return cl
}

// With creates a child logger with persistent fields.
//
// Parameters:
//   - fields: The fields to add to the child logger.
//
// Returns:
//   - Logger: A new logger instance with the specified fields.
func (cl *CtxLogger) With(fields map[string]any) Logger {
	child := &CtxLogger{
		ctx:    cl.ctx,
		opts:   cl.opts,
		fields: make(map[string]any, len(cl.fields)+len(fields)),
		state:  cl.state, // Share the same state
	}

	// Copy parent fields
	for k, v := range cl.fields {
		child.fields[k] = v
	}
	// Add new fields
	for k, v := range fields {
		child.fields[k] = v
	}

	// Copy the atomic level
	child.lvl.Store(cl.lvl.Load())

	return child
}

// Close flushes async logs (if enabled).
//
// This method stops the async worker and waits for all pending logs to be processed.
func (cl *CtxLogger) Close() {
	if cl.state == nil || cl.state.ch == nil {
		return
	}
	cl.state.once.Do(func() {
		close(cl.state.ch)
		cl.state.wg.Wait()
	})
}

// worker processes log events from the async channel
func worker(st *sharedState) {
	defer st.wg.Done()
	for ev := range st.ch {
		// Write to the configured writer for that event
		if ev.cfg != nil && ev.cfg.Writer != nil {
			start := time.Now()
			_, _ = ev.cfg.Writer.Write(ev.bytes)
			if ev.cfg.AppendNewline && (len(ev.bytes) == 0 || ev.bytes[len(ev.bytes)-1] != '\n') {
				_, _ = ev.cfg.Writer.Write([]byte("\n"))
			}
			if ev.cfg.Callback != nil {
				ev.cfg.Callback(ev.bytes)
			}

			// Update sink latency metrics if available
			// This will be properly implemented when we move metrics
			_ = time.Since(start)
		}

		// Update queue depth metrics if available
		// This will be properly implemented when we move metrics
		_ = len(st.ch)
	}
}

func (cl *CtxLogger) allowed(level LogLevel) bool {
	cur := cl.lvl.Load().(LogLevel)
	return cur >= level
}

// getLevelCfg safely gets a level configuration with fallback to defaults
func (cl *CtxLogger) getLevelCfg(level string) *LogLevelCfg {
	if cl.opts.LogLevelOpts == nil {
		return DefaultLogLevelOpts().Info // fallback
	}

	switch level {
	case "Debug":
		if cl.opts.LogLevelOpts.Debug != nil {
			return cl.opts.LogLevelOpts.Debug
		}
		return DefaultLogLevelOpts().Debug
	case "Trace":
		if cl.opts.LogLevelOpts.Trace != nil {
			return cl.opts.LogLevelOpts.Trace
		}
		return DefaultLogLevelOpts().Trace
	case "Info":
		if cl.opts.LogLevelOpts.Info != nil {
			return cl.opts.LogLevelOpts.Info
		}
		return DefaultLogLevelOpts().Info
	case "Warn":
		if cl.opts.LogLevelOpts.Warn != nil {
			return cl.opts.LogLevelOpts.Warn
		}
		return DefaultLogLevelOpts().Warn
	case "Error":
		if cl.opts.LogLevelOpts.Error != nil {
			return cl.opts.LogLevelOpts.Error
		}
		return DefaultLogLevelOpts().Error
	case "Fatal":
		if cl.opts.LogLevelOpts.Fatal != nil {
			return cl.opts.LogLevelOpts.Fatal
		}
		return DefaultLogLevelOpts().Fatal
	default:
		return DefaultLogLevelOpts().Info
	}
}

// SetLevel dynamically changes the logging level at runtime.
//
// Parameters:
//   - level: The new logging level to set.
func (cl *CtxLogger) SetLevel(level LogLevel) {
	cl.lvl.Store(level)
}

// GetLevel returns the current logging level.
//
// Returns:
//   - LogLevel: The current logging level.
func (cl *CtxLogger) GetLevel() LogLevel {
	return cl.lvl.Load().(LogLevel)
}

// GetLogLevelOpts returns the logging level options.
//
// Returns:
//   - *LogLevelOpts: The logging level options.
func (cl *CtxLogger) GetLogLevelOpts() *LogLevelOpts {
	return cl.opts.LogLevelOpts
}

func (cl *CtxLogger) emit(
	cfg *LogLevelCfg, payload any, useANSI bool,
) {
	b := cl.encodePayload(cfg, payload, useANSI)

	// Update metrics if available
	// This will be properly implemented when we move metrics
	if st := cl.state; st != nil && st.metrics != nil {
		// Metrics update logic will go here
		if st.ch != nil {
			// Queue depth update
		}
	}

	if st := cl.state; st != nil && st.ch != nil {
		// async path: enqueue the event with writer info
		st.ch <- logEvent{cfg: cfg, bytes: b}
		return
	}
	// sync path writes directly
	if _, err := cfg.Writer.Write(b); err == nil {
		if cfg.AppendNewline && (len(b) == 0 || b[len(b)-1] != '\n') {
			_, _ = cfg.Writer.Write([]byte("\n"))
		}
	}
	if cfg.Callback != nil {
		cfg.Callback(b)
	}
}

func (cl *CtxLogger) encodePayload(
	cfg *LogLevelCfg, v any, useANSI bool,
) []byte {
	var raw []byte
	var err error

	// Use the configured formatter
	if cl.opts.Formatter != nil {
		raw, err = cl.opts.Formatter.Format(v.(LogMessage))
	} else {
		// Fallback to JSON
		raw, err = json.Marshal(v)
	}

	if err != nil {
		raw = []byte(fmt.Sprintf("{\"error\":\"failed to encode: %v\"}", err))
	}

	// Apply ANSI coloring if enabled
	if useANSI && cfg.Color != "" {
		colored := fmt.Sprintf("%s%s%s", cfg.Color, string(raw), ansi.ANSICodeReset)
		return []byte(colored)
	}

	return raw
}

// Debug logs a debug message.
//
// Parameters:
//   - messages: The messages to log.
func (cl *CtxLogger) Debug(messages ...any) {
	cfg := cl.getLevelCfg("Debug")
	if !cl.allowed(cfg.Level) {
		return
	}
	msg := cl.createLogMessage(cfg.Severity, cl.opts.GetExtraData(cl.ctx),
		messages...)
	cl.emit(cfg, msg, cl.opts.AnsiCodes)
}

// Trace logs a trace message.
//
// Parameters:
//   - messages: The messages to log.
func (cl *CtxLogger) Trace(messages ...any) {
	cfg := cl.getLevelCfg("Trace")
	if !cl.allowed(cfg.Level) {
		return
	}
	msg := cl.createLogMessage(cfg.Severity, cl.opts.GetExtraData(cl.ctx),
		messages...)
	cl.emit(cfg, msg, cl.opts.AnsiCodes)
}

// Info logs an info message.
//
// Parameters:
//   - messages: The messages to log.
func (cl *CtxLogger) Info(messages ...any) {
	cfg := cl.getLevelCfg("Info")
	if !cl.allowed(cfg.Level) {
		return
	}
	msg := cl.createLogMessage(cfg.Severity, cl.opts.GetExtraData(cl.ctx),
		messages...)
	cl.emit(cfg, msg, cl.opts.AnsiCodes)
}

// Warn logs a warning message.
//
// Parameters:
//   - messages: The messages to log.
func (cl *CtxLogger) Warn(messages ...any) {
	cfg := cl.getLevelCfg("Warn")
	if !cl.allowed(cfg.Level) {
		return
	}
	msg := cl.createLogMessage(cfg.Severity, cl.opts.GetExtraData(cl.ctx),
		messages...)
	cl.emit(cfg, msg, cl.opts.AnsiCodes)
}

// Error logs an error message.
//
// Parameters:
//   - messages: The messages to log.
func (cl *CtxLogger) Error(messages ...any) {
	cfg := cl.getLevelCfg("Error")
	if !cl.allowed(cfg.Level) {
		return
	}
	msg := cl.createLogMessage(cfg.Severity, cl.opts.GetExtraData(cl.ctx),
		messages...)
	cl.emit(cfg, msg, cl.opts.AnsiCodes)
}

// Fatal logs a fatal message.
//
// Parameters:
//   - messages: The messages to log.
func (cl *CtxLogger) Fatal(messages ...any) {
	cfg := cl.getLevelCfg("Fatal")
	if !cl.allowed(cfg.Level) {
		return
	}
	msg := cl.createLogMessage(cfg.Severity, cl.opts.GetExtraData(cl.ctx),
		messages...)
	cl.emit(cfg, msg, cl.opts.AnsiCodes)
	// Do not call cfg.Callback again; emit already did.
}

// Debugf logs a formatted debug message.
//
// Parameters:
//   - format: The format string.
//   - params: The parameters for the format string.
func (cl *CtxLogger) Debugf(format string, params ...any) {
	cl.Debug(fmt.Sprintf(format, params...))
}

// Tracef logs a formatted trace message.
//
// Parameters:
//   - format: The format string.
//   - params: The parameters for the format string.
func (cl *CtxLogger) Tracef(format string, params ...any) {
	cl.Trace(fmt.Sprintf(format, params...))
}

// Infof logs a formatted info message.
//
// Parameters:
//   - format: The format string.
//   - params: The parameters for the format string.
func (cl *CtxLogger) Infof(format string, params ...any) {
	cl.Info(fmt.Sprintf(format, params...))
}

// Warnf logs a formatted warning message.
//
// Parameters:
//   - format: The format string.
//   - params: The parameters for the format string.
func (cl *CtxLogger) Warnf(format string, params ...any) {
	cl.Warn(fmt.Sprintf(format, params...))
}

// Errorf logs a formatted error message.
//
// Parameters:
//   - format: The format string.
//   - params: The parameters for the format string.
func (cl *CtxLogger) Errorf(format string, params ...any) {
	cl.Error(fmt.Sprintf(format, params...))
}

// Fatalf logs a formatted fatal message.
//
// Parameters:
//   - format: The format string.
//   - params: The parameters for the format string.
func (cl *CtxLogger) Fatalf(format string, params ...any) {
	cl.Fatal(fmt.Sprintf(format, params...))
}

// Msgf logs with custom severity and color.
//
// Parameters:
//   - severity: The log severity level.
//   - color: The ANSI color code.
//   - format: The format string.
//   - params: The parameters for the format string.
func (cl *CtxLogger) Msgf(
	severity LogSeverity, color string, format string, params ...any,
) {
	msgText := fmt.Sprintf(format, params...)
	var key string
	switch severity {
	case "DEBUG":
		key = "Debug"
	case "TRACE":
		key = "Trace"
	case "INFO":
		key = "Info"
	case "WARN":
		key = "Warn"
	case "ERROR":
		key = "Error"
	case "FATAL":
		key = "Fatal"
	default:
		key = "Info"
	}
	cfg := cl.getLevelCfg(key)
	if !cl.allowed(cfg.Level) {
		return
	}
	msg := cl.createLogMessage(cfg.Severity, cl.opts.GetExtraData(cl.ctx), msgText)

	tmp := *cfg
	if c := normalizeColor(color); c != "" {
		tmp.Color = c
	}
	cl.emit(&tmp, msg, cl.opts.AnsiCodes)
}

func normalizeColor(c string) string {
	if c == "" {
		return ""
	}
	if strings.HasPrefix(c, "\033[") {
		return c
	}
	switch strings.ToLower(strings.TrimSpace(c)) {
	case "red":
		return string(ansi.ANSICodeRed)
	case "green":
		return string(ansi.ANSICodeLightGreen)
	case "yellow":
		return string(ansi.ANSICodeBrightYellow)
	case "orange":
		return string(ansi.ANSICodeOrange)
	case "blue":
		return string(ansi.ANSICodeLightBlue)
	case "magenta", "purple":
		return string(ansi.ANSICodeMagenta)
	case "cyan":
		return string(ansi.ANSICodeCyan)
	case "gray", "grey":
		return string(ansi.ANSICodeGray)
	default:
		return ""
	}
}

// createLogMessage creates a structured log message with proper KV merging
func (cl *CtxLogger) createLogMessage(
	severity LogSeverity, extra *ExtraData, messages ...any,
) LogMessage {
	if len(messages) == 0 {
		return NewLogMessage(severity, nil, nil, extra)
	}

	var merged map[string]any
	var other []any

	// Process all arguments after the first message
	for i := 1; i < len(messages); i++ {
		switch v := messages[i].(type) {
		case map[string]any:
			if merged == nil {
				merged = make(map[string]any)
			}
			for k, vv := range v {
				merged[k] = vv
			}
		default:
			other = append(other, v)
		}
	}

	// Merge persistent fields
	if len(cl.fields) > 0 {
		if merged == nil {
			merged = make(map[string]any)
		}
		for k, v := range cl.fields {
			merged[k] = v
		}
	}

	// Attach other non-map args if present
	var data any
	if merged != nil && len(merged) > 0 {
		if len(other) > 0 {
			merged["data"] = other
		}
		data = merged
	} else if len(other) > 0 {
		data = other
	}

	return NewLogMessage(severity, messages[0], data, extra)
}

// ErrorLogger provides structured error logging
type ErrorLogger struct {
	cl  *CtxLogger
	err error
}

// Err creates an ErrorLogger for the given error.
//
// Parameters:
//   - err: The error to log.
//
// Returns:
//   - *ErrorLogger: An ErrorLogger instance for structured error logging.
func (cl *CtxLogger) Err(err error) *ErrorLogger {
	return &ErrorLogger{cl: cl, err: err}
}

// Msg logs the error with the given message.
//
// Parameters:
//   - msg: The message to log with the error.
func (el *ErrorLogger) Msg(msg string) {
	el.cl.Error(msg, KV("error", el.err.Error()))
}

// Msgf logs the error with a formatted message.
//
// Parameters:
//   - format: The format string.
//   - params: The parameters for the format string.
func (el *ErrorLogger) Msgf(format string, params ...any) {
	el.cl.Error(fmt.Sprintf(format, params...), KV("error", el.err.Error()))
}
