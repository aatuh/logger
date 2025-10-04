package core

import (
	"context"
	"fmt"
	"io"
	"strings"
	"time"
)

// LogLevel represents the numeric threshold for messages.
// Higher value == more verbose.
type LogLevel int

// LogSeverity represents the severity string.
type LogSeverity string

// LogMessage is the structured payload.
type LogMessage struct {
	Severity LogSeverity `json:"severity"`
	Message  any         `json:"message"`
	Data     any         `json:"data,omitempty"`
	Extra    any         `json:"extra,omitempty"`
}

func NewLogMessage(
	severity LogSeverity, message any, data any, extra any,
) LogMessage {
	return LogMessage{
		Severity: severity,
		Message:  message,
		Data:     data,
		Extra:    extra,
	}
}

type LogLevelCfg struct {
	Level         LogLevel
	Severity      LogSeverity
	Color         string // ANSI code as string
	Writer        io.Writer
	Callback      func(data []byte)
	AppendNewline bool // controls newline writes by core
}

type LogLevelOpts struct {
	Debug *LogLevelCfg
	Trace *LogLevelCfg
	Info  *LogLevelCfg
	Warn  *LogLevelCfg
	Error *LogLevelCfg
	Fatal *LogLevelCfg
}

// Formatter defines the interface for log message formatting.
type Formatter interface {
	Format(msg LogMessage) ([]byte, error)
}

// FormatterFunc is a function type that implements Formatter.
type FormatterFunc func(LogMessage) ([]byte, error)

// Format formats a log message using the function.
//
// Parameters:
//   - msg: The log message to format.
//
// Returns:
//   - []byte: The formatted message bytes.
//   - error: Any error that occurred during formatting.
func (f FormatterFunc) Format(msg LogMessage) ([]byte, error) {
	return f(msg)
}

// GetExtraDataFunc is a function type for getting extra data from context.
type GetExtraDataFunc func(context.Context) *ExtraData

// ExtraData represents additional context data.
type ExtraData struct {
	TraceID   string    `json:"trace_id,omitempty"`
	SpanID    string    `json:"span_id,omitempty"`
	UserID    string    `json:"user_id,omitempty"`
	RequestID string    `json:"request_id,omitempty"`
	Timestamp time.Time `json:"timestamp,omitempty"`
}

// LogOpts contains all logger configuration.
type LogOpts struct {
	LoggingLevel LogLevel
	Compact      bool
	AnsiCodes    bool
	GetExtraData GetExtraDataFunc
	LogLevelOpts *LogLevelOpts
	AsyncBuffer  int
	Formatter    Formatter
}

// DefaultLogLevelOpts returns the default level configuration.
func DefaultLogLevelOpts() *LogLevelOpts {
	return &LogLevelOpts{
		Debug: &LogLevelCfg{
			Level:         LogLevel(100),
			Severity:      LogSeverity("DEBUG"),
			Color:         "\033[90m", // Gray
			Writer:        nil,        // Will be set by facade
			AppendNewline: true,
		},
		Trace: &LogLevelCfg{
			Level:         LogLevel(80),
			Severity:      LogSeverity("TRACE"),
			Color:         "\033[35m", // Magenta
			Writer:        nil,        // Will be set by facade
			AppendNewline: true,
		},
		Info: &LogLevelCfg{
			Level:         LogLevel(60),
			Severity:      LogSeverity("INFO"),
			Color:         "\033[36m", // Cyan
			Writer:        nil,        // Will be set by facade
			AppendNewline: true,
		},
		Warn: &LogLevelCfg{
			Level:         LogLevel(40),
			Severity:      LogSeverity("WARN"),
			Color:         "\033[33m", // Orange
			Writer:        nil,        // Will be set by facade
			AppendNewline: true,
		},
		Error: &LogLevelCfg{
			Level:         LogLevel(20),
			Severity:      LogSeverity("ERROR"),
			Color:         "\033[31m", // Red
			Writer:        nil,        // Will be set by facade
			AppendNewline: true,
		},
		Fatal: &LogLevelCfg{
			Level:         LogLevel(0),
			Severity:      LogSeverity("FATAL"),
			Color:         "\033[93m", // Bright Yellow
			Writer:        nil,        // Will be set by facade
			Callback:      func(_ []byte) { /* Will be set by facade */ },
			AppendNewline: true,
		},
	}
}

// DefaultLogOpts returns the default logger options.
func DefaultLogOpts() LogOpts {
	return LogOpts{
		LoggingLevel: DefaultLogLevelOpts().Info.Level,
		Compact:      false,
		AnsiCodes:    false, // Will be set by facade
		GetExtraData: func(context.Context) *ExtraData { return nil },
		LogLevelOpts: DefaultLogLevelOpts(),
		AsyncBuffer:  0,
		Formatter:    nil, // Will be set by facade
	}
}

// KV creates a key-value pair for structured logging.
func KV(key string, value any) map[string]any {
	return map[string]any{key: value}
}

// LoggingLevelStrToInt converts a string level to LogLevel.
func LoggingLevelStrToInt(level string) (LogLevel, error) {
	switch strings.ToUpper(level) {
	case "FATAL":
		return LogLevel(0), nil
	case "ERROR":
		return LogLevel(20), nil
	case "WARN":
		return LogLevel(40), nil
	case "INFO":
		return LogLevel(60), nil
	case "TRACE":
		return LogLevel(80), nil
	case "DEBUG":
		return LogLevel(100), nil
	default:
		return 0, fmt.Errorf("invalid logging level %q", level)
	}
}
