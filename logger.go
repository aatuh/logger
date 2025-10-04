package logger

import (
	"context"
	"os"
	"time"

	"github.com/aatuh/logger/v2/ansi"
	"github.com/aatuh/logger/v2/config"
	"github.com/aatuh/logger/v2/core"
	"github.com/aatuh/logger/v2/format"
	"github.com/aatuh/logger/v2/internal/iowriter"
	"github.com/aatuh/logger/v2/obs"
	"github.com/aatuh/logger/v2/security"
	"github.com/aatuh/logger/v2/sinks"
)

// ----- Public interface (facade) -----

// Logger is the high-level interface apps use.
type Logger = core.Logger

// New constructs a production-ready logger with sensible defaults.
// Compose it with options for sinks, formatting, security, and metrics.
func New(ctx context.Context, opts ...Option) Logger {
	// Defaults that make sense in most places.
	defLevels := core.DefaultLogLevelOpts()
	useANSI := ansi.ShouldUseANSI()
	formatter := &format.JSONFormatter{Compact: false}

	clo := core.LogOpts{
		LoggingLevel: defLevels.Info.Level,
		Compact:      false,
		AnsiCodes:    useANSI,
		GetExtraData: func(context.Context) *core.ExtraData { return nil },
		LogLevelOpts: defLevels,
		AsyncBuffer:  0,
		Formatter:    formatter,
	}

	cfg := &buildConfig{
		ctx:      ctx,
		opts:     &clo,
		metrics:  nil,
		scrubber: nil,
		limiter:  nil,
		allow:    nil,
		sinks:    nil,
	}

	// Apply options
	for _, o := range opts {
		o(cfg)
	}

	// Bridge sinks into core via io.Writer, per level.
	// If no sinks provided, default to stdout/stderr writers.
	levelCfg := cfg.opts.LogLevelOpts
	if cfg.sinks != nil {
		// Build per-level writers from provided sinks.
		wInfo := iowriter.SinkWriter{Ctx: ctx, Sink: cfg.sinks.Stdout}
		wErr := iowriter.SinkWriter{Ctx: ctx, Sink: cfg.sinks.Stderr}
		if levelCfg.Info != nil {
			levelCfg.Info.Writer = &wInfo
			levelCfg.Info.AppendNewline = false
		}
		if levelCfg.Debug != nil {
			levelCfg.Debug.Writer = &wInfo
			levelCfg.Debug.AppendNewline = false
		}
		if levelCfg.Trace != nil {
			levelCfg.Trace.Writer = &wInfo
			levelCfg.Trace.AppendNewline = false
		}
		if levelCfg.Warn != nil {
			levelCfg.Warn.Writer = &wErr
			levelCfg.Warn.AppendNewline = false
		}
		if levelCfg.Error != nil {
			levelCfg.Error.Writer = &wErr
			levelCfg.Error.AppendNewline = false
		}
		if levelCfg.Fatal != nil {
			levelCfg.Fatal.Writer = &wErr
			levelCfg.Fatal.AppendNewline = false
		}
	} else {
		// Ensure sane stdout/stderr even if caller replaced LogLevelOpts.
		if levelCfg.Info != nil && levelCfg.Info.Writer == nil {
			levelCfg.Info.Writer = os.Stdout
		}
		if levelCfg.Debug != nil && levelCfg.Debug.Writer == nil {
			levelCfg.Debug.Writer = os.Stdout
		}
		if levelCfg.Trace != nil && levelCfg.Trace.Writer == nil {
			levelCfg.Trace.Writer = os.Stdout
		}
		if levelCfg.Warn != nil && levelCfg.Warn.Writer == nil {
			levelCfg.Warn.Writer = os.Stderr
		}
		if levelCfg.Error != nil && levelCfg.Error.Writer == nil {
			levelCfg.Error.Writer = os.Stderr
		}
		if levelCfg.Fatal != nil && levelCfg.Fatal.Writer == nil {
			levelCfg.Fatal.Writer = os.Stderr
		}
	}

	// Wire metrics if present.
	var cl *core.CtxLogger
	if cfg.metrics != nil {
		cl = core.NewCtxLoggerWithMetrics(ctx, cfg.opts, cfg.metrics)
	} else {
		cl = core.NewCtxLogger(ctx, cfg.opts)
	}

	// If security tools are provided, wrap formatting via a tiny shim.
	// This keeps core unaware of scrubbers/limits/allowlist.
	if cfg.scrubber != nil || cfg.limiter != nil || cfg.allow != nil {
		cl = wrapSecurity(cl, cfg)
	}

	// Ensure FATAL exits the process
	levelOpts := cl.GetLogLevelOpts()
	if levelOpts.Fatal != nil && levelOpts.Fatal.Callback == nil {
		levelOpts.Fatal.Callback = func(_ []byte) { os.Exit(1) }
	}

	return cl
}

// NewSmart uses your environment-aware builder as defaults.
func NewSmart(ctx context.Context, extra core.GetExtraDataFunc, opts ...Option) Logger {
	scb := config.NewSmartConfigBuilder()
	scb.WithLevel("LEVEL").WithFormat("FORMAT").
		WithCompact("COMPACT").WithAnsiCodes("COLOR").
		WithAsyncBuffer("ASYNC_BUF")
	scb.WithSmartDefaults().
		WithEnvironmentDetection().WithExtraData(extra)

	// Convert to facade options and pass through.
	base := scb.Build()
	args := []Option{
		WithLevel(base.LoggingLevel),
		WithFormatter(base.Formatter),
		WithAnsi(base.AnsiCodes),
		WithAsyncBuffer(base.AsyncBuffer),
	}
	args = append(args, opts...)
	return New(ctx, args...)
}

// Quick presets.
func NewProduction(ctx context.Context, opts ...Option) Logger {
	def := []Option{
		WithLevel(core.DefaultLogLevelOpts().Info.Level),
		WithFormatter(&format.JSONFormatter{Compact: true}),
		WithAnsi(false),
		WithAsyncBuffer(1000),
	}
	return New(ctx, append(def, opts...)...)
}
func NewDevelopment(ctx context.Context, opts ...Option) Logger {
	def := []Option{
		WithLevel(core.DefaultLogLevelOpts().Debug.Level),
		WithFormatter(&format.ConsoleFormatter{}),
		WithAnsi(ansi.ShouldUseANSI()),
		WithAsyncBuffer(0),
	}
	return New(ctx, append(def, opts...)...)
}
func NewTest(ctx context.Context, opts ...Option) Logger {
	def := []Option{
		WithLevel(core.DefaultLogLevelOpts().Debug.Level),
		WithFormatter(&format.JSONFormatter{Compact: true}),
		WithAnsi(false),
		WithAsyncBuffer(0),
	}
	return New(ctx, append(def, opts...)...)
}

// ----- Options -----

type buildConfig struct {
	ctx      context.Context
	opts     *core.LogOpts
	metrics  *obs.Metrics
	scrubber *security.SecretScrubber
	limiter  *security.SizeLimiter
	allow    *security.SchemaAllowlist
	sinks    *StdSinks
}

type Option func(*buildConfig)

func WithLevel(level core.LogLevel) Option {
	return func(b *buildConfig) { b.opts.LoggingLevel = level }
}
func WithFormatter(f core.Formatter) Option {
	return func(b *buildConfig) { b.opts.Formatter = f }
}
func WithAnsi(enabled bool) Option {
	return func(b *buildConfig) { b.opts.AnsiCodes = enabled }
}
func WithAsyncBuffer(size int) Option {
	return func(b *buildConfig) { b.opts.AsyncBuffer = size }
}
func WithExtraData(fn core.GetExtraDataFunc) Option {
	return func(b *buildConfig) { b.opts.GetExtraData = fn }
}
func WithMetrics(m *obs.Metrics) Option {
	return func(b *buildConfig) { b.metrics = m }
}
func WithSecretScrubber(s *security.SecretScrubber) Option {
	return func(b *buildConfig) { b.scrubber = s }
}
func WithSizeLimiter(maxBytes, maxDepth int) Option {
	return func(b *buildConfig) { b.limiter = security.NewSizeLimiter(maxBytes, maxDepth) }
}
func WithAllowlist(fields ...string) Option {
	return func(b *buildConfig) { b.allow = security.NewSchemaAllowlist(fields...) }
}

// StdSinks groups common stdout/stderr sinks used by the facade.
type StdSinks struct {
	Stdout sinks.Sink
	Stderr sinks.Sink
}

// WithStdSinks sets the sinks for stdout/stderr paths.
func WithStdSinks(out sinks.Sink, err sinks.Sink) Option {
	return func(b *buildConfig) { b.sinks = &StdSinks{Stdout: out, Stderr: err} }
}

// Common sink constructors you can re-export for convenience.
func StdoutSink() sinks.Sink { return &sinks.StdoutSink{} }
func StderrSink() sinks.Sink { return &sinks.StderrSink{} }

// Compose typical reliable pipelines.
func ReliableHTTPSinks(url string, headers map[string]string) *StdSinks {
	httpSink := sinks.NewHTTPSink(url, headers)
	retry := sinks.NewRetrySink(httpSink, 2, 100*time.Millisecond)
	cb := sinks.NewCircuitBreakerSink(retry, 3, 5*time.Second)
	// Spool on error path to disk; still return split stdout/stderr for levels.
	spoolOut, _ := sinks.NewSpoolSink(cb, "/tmp/logger_stdout.spool")
	spoolErr, _ := sinks.NewSpoolSink(cb, "/tmp/logger_stderr.spool")
	return &StdSinks{Stdout: spoolOut, Stderr: spoolErr}
}

// ----- Security wrapping (optional) -----

// wrapSecurity returns a proxy logger that applies scrub/limit/allowlist
// to LogMessage right before formatting.
func wrapSecurity(base *core.CtxLogger, cfg *buildConfig) *core.CtxLogger {
	// Replace the formatter with a security-aware one.
	orig := cfg.opts.Formatter
	cfg.opts.Formatter = core.FormatterFunc(func(m core.LogMessage) ([]byte, error) {
		msg := m
		if cfg.allow != nil {
			// Only filter structured maps; non-maps pass through.
			if mp, ok := toMap(msg.Data); ok {
				msg.Data = cfg.allow.FilterMap(mp)
			}
		}
		if cfg.scrubber != nil {
			msg = cfg.scrubber.ScrubLogMessage(msg)
		}
		if cfg.limiter != nil {
			msg = cfg.limiter.LimitSize(msg)
		}
		return orig.Format(msg)
	})
	return base
}

func toMap(v any) (map[string]any, bool) {
	m, ok := v.(map[string]any)
	return m, ok
}

// ----- Backward-compatible helpers -----

// Keep your old helpers delegating to the facade so users do not break.
func NewJSONLogger(ctx context.Context, compact bool) Logger {
	f := &format.JSONFormatter{Compact: compact}
	return New(ctx, WithFormatter(f), WithAnsi(ansi.ShouldUseANSI()))
}
func NewLogfmtLogger(ctx context.Context) Logger {
	return New(ctx, WithFormatter(&format.LogfmtFormatter{}), WithAnsi(ansi.ShouldUseANSI()))
}
func NewECSLogger(ctx context.Context) Logger {
	return New(ctx, WithFormatter(&format.ECSFormatter{}), WithAnsi(false))
}
func NewGCPLogger(ctx context.Context) Logger {
	return New(ctx, WithFormatter(&format.GCPFormatter{}), WithAnsi(false))
}
func NewConsoleLogger(ctx context.Context) Logger {
	return New(ctx, WithFormatter(&format.ConsoleFormatter{}), WithAnsi(ansi.ShouldUseANSI()))
}

// ----- Re-exports for convenience -----

// Core types
type (
	LogLevel    = core.LogLevel
	LogSeverity = core.LogSeverity
	ErrorLogger = core.ErrorLogger
	ExtraData   = core.ExtraData
)

// Core functions
var (
	DefaultLogLevelOpts = core.DefaultLogLevelOpts
	KV                  = core.KV
)

// Formatter types
type (
	JSONFormatter    = format.JSONFormatter
	LogfmtFormatter  = format.LogfmtFormatter
	ECSFormatter     = format.ECSFormatter
	GCPFormatter     = format.GCPFormatter
	ConsoleFormatter = format.ConsoleFormatter
)

// Security types
type (
	SecretScrubber  = security.SecretScrubber
	SizeLimiter     = security.SizeLimiter
	SchemaAllowlist = security.SchemaAllowlist
)

// Security functions
var (
	NewSecretScrubber  = security.NewSecretScrubber
	NewSizeLimiter     = security.NewSizeLimiter
	NewSchemaAllowlist = security.NewSchemaAllowlist
)

// Sink types
type (
	Sink               = sinks.Sink
	HTTPSink           = sinks.HTTPSink
	RetrySink          = sinks.RetrySink
	CircuitBreakerSink = sinks.CircuitBreakerSink
	SpoolSink          = sinks.SpoolSink
)

// Sink functions
var (
	NewHTTPSink           = sinks.NewHTTPSink
	NewRetrySink          = sinks.NewRetrySink
	NewCircuitBreakerSink = sinks.NewCircuitBreakerSink
	NewSpoolSink          = sinks.NewSpoolSink
)

// Config types
type (
	ConfigBuilder      = config.ConfigBuilder
	SmartConfigBuilder = config.SmartConfigBuilder
)

// Config functions
var (
	NewConfigBuilder      = config.NewConfigBuilder
	NewSmartConfigBuilder = config.NewSmartConfigBuilder
	FromEnv               = config.FromEnv
)

// Observability types
type (
	Metrics            = obs.Metrics
	Health             = obs.Health
	PrometheusExporter = obs.PrometheusExporter
)

// Observability functions
var (
	NewMetrics            = obs.NewMetrics
	NewHealth             = obs.NewHealth
	NewPrometheusExporter = obs.NewPrometheusExporter
)

// ANSI types and functions
type (
	ANSICode = ansi.ANSICode
)

var (
	ANSICodeReset        = ansi.ANSICodeReset
	ANSICodeRed          = ansi.ANSICodeRed
	ANSICodeLightGreen   = ansi.ANSICodeLightGreen
	ANSICodeOrange       = ansi.ANSICodeOrange
	ANSICodeLightBlue    = ansi.ANSICodeLightBlue
	ANSICodeMagenta      = ansi.ANSICodeMagenta
	ANSICodeCyan         = ansi.ANSICodeCyan
	ANSICodeGray         = ansi.ANSICodeGray
	ANSICodeBrightYellow = ansi.ANSICodeBrightYellow
	ShouldUseANSI        = ansi.ShouldUseANSI
)
