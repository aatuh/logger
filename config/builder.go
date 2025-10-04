package config

import (
	"context"
	"os"
	"strconv"
	"strings"

	"github.com/aatuh/logger/v2/core"
	"github.com/aatuh/logger/v2/format"
)

// ConfigProvider defines an interface for fetching configuration values.
type ConfigProvider interface {
	GetString(key string) string
	GetInt(key string) int
	GetBool(key string) bool
	GetStringSlice(key string) []string
}

// EnvConfigProvider implements ConfigProvider using environment variables.
type EnvConfigProvider struct {
	prefix string
}

// NewEnvConfigProvider creates a new EnvConfigProvider with an optional prefix.
func NewEnvConfigProvider(prefix string) *EnvConfigProvider {
	return &EnvConfigProvider{prefix: prefix}
}

// GetString retrieves a string value from environment variables.
//
// Parameters:
//   - key: The environment variable key (without prefix).
//
// Returns:
//   - string: The environment variable value.
func (e *EnvConfigProvider) GetString(key string) string {
	return os.Getenv(e.prefix + key)
}

// GetInt retrieves an integer value from environment variables.
//
// Parameters:
//   - key: The environment variable key (without prefix).
//
// Returns:
//   - int: The environment variable value as integer, 0 if not set or invalid.
func (e *EnvConfigProvider) GetInt(key string) int {
	val := os.Getenv(e.prefix + key)
	if val == "" {
		return 0
	}
	i, err := strconv.Atoi(val)
	if err != nil {
		return 0
	}
	return i
}

// GetBool retrieves a boolean value from environment variables.
//
// Parameters:
//   - key: The environment variable key (without prefix).
//
// Returns:
//   - bool: The environment variable value as boolean.
func (e *EnvConfigProvider) GetBool(key string) bool {
	val := os.Getenv(e.prefix + key)
	return strings.ToLower(val) == "true" || val == "1"
}

// GetStringSlice retrieves a string slice value from environment variables.
//
// Parameters:
//   - key: The environment variable key (without prefix).
//
// Returns:
//   - []string: The environment variable value as string slice.
func (e *EnvConfigProvider) GetStringSlice(key string) []string {
	val := os.Getenv(e.prefix + key)
	if val == "" {
		return nil
	}
	return strings.Split(val, ",")
}

// ConfigBuilder provides a fluent API for building LogOpts.
type ConfigBuilder struct {
	provider ConfigProvider
	opts     *core.LogOpts
}

// NewConfigBuilder creates a new ConfigBuilder with default options.
func NewConfigBuilder() *ConfigBuilder {
	opts := core.DefaultLogOpts()
	return &ConfigBuilder{
		provider: NewEnvConfigProvider(""), // Default to no prefix
		opts:     &opts,
	}
}

// FromEnv creates a ConfigBuilder that reads from environment variables with a given prefix.
func FromEnv(prefix string) *ConfigBuilder {
	opts := core.DefaultLogOpts()
	return &ConfigBuilder{
		provider: NewEnvConfigProvider(prefix),
		opts:     &opts,
	}
}

// WithProvider sets the configuration provider.
//
// Parameters:
//   - provider: The configuration provider to use.
//
// Returns:
//   - *ConfigBuilder: The builder for method chaining.
func (cb *ConfigBuilder) WithProvider(provider ConfigProvider) *ConfigBuilder {
	cb.provider = provider
	return cb
}

// WithLevel sets the logging level from configuration.
//
// Parameters:
//   - key: The configuration key for the logging level.
//
// Returns:
//   - *ConfigBuilder: The builder for method chaining.
func (cb *ConfigBuilder) WithLevel(key string) *ConfigBuilder {
	levelStr := cb.provider.GetString(key)
	if levelStr != "" {
		level, err := core.LoggingLevelStrToInt(levelStr)
		if err == nil {
			cb.opts.LoggingLevel = level
		}
	}
	return cb
}

// WithFormat sets the formatter from config.
func (cb *ConfigBuilder) WithFormat(key string) *ConfigBuilder {
	formatStr := strings.ToLower(cb.provider.GetString(key))
	switch formatStr {
	case "json":
		cb.opts.Formatter = &format.JSONFormatter{Compact: cb.opts.Compact}
	case "logfmt":
		cb.opts.Formatter = &format.LogfmtFormatter{}
	case "ecs":
		cb.opts.Formatter = &format.ECSFormatter{}
	case "gcp":
		cb.opts.Formatter = &format.GCPFormatter{}
	case "console":
		cb.opts.Formatter = &format.ConsoleFormatter{}
	}
	return cb
}

// WithCompact sets compact mode for JSON formatter from config.
func (cb *ConfigBuilder) WithCompact(key string) *ConfigBuilder {
	if val := cb.provider.GetString(key); val != "" {
		cb.opts.Compact = cb.provider.GetBool(key)
		if jsonFormatter, ok := cb.opts.Formatter.(*format.JSONFormatter); ok {
			jsonFormatter.Compact = cb.opts.Compact
		}
	}
	return cb
}

// WithAnsiCodes sets ANSI codes usage from config.
func (cb *ConfigBuilder) WithAnsiCodes(key string) *ConfigBuilder {
	if val := cb.provider.GetString(key); val != "" {
		cb.opts.AnsiCodes = cb.provider.GetBool(key)
	}
	return cb
}

// WithAsyncBuffer sets the async buffer size from config.
func (cb *ConfigBuilder) WithAsyncBuffer(key string) *ConfigBuilder {
	if bufferSize := cb.provider.GetInt(key); bufferSize > 0 {
		cb.opts.AsyncBuffer = bufferSize
	}
	return cb
}

// WithSinks configures sinks from config
func (cb *ConfigBuilder) WithSinks(key string) *ConfigBuilder {
	sinks := cb.provider.GetStringSlice(key)
	if len(sinks) > 0 {
		// Parse sink configurations
		// Expected format: ["stdout", "stderr", "file:/path/to/file", "http:https://endpoint"]
		for _, sink := range sinks {
			switch {
			case sink == "stdout":
				// stdout sink - handled by default
			case sink == "stderr":
				// stderr sink - handled by default
			case strings.HasPrefix(sink, "file:"):
				// file sink - would need to be handled by facade
				path := strings.TrimPrefix(sink, "file:")
				_ = path // placeholder for file sink creation
			case strings.HasPrefix(sink, "http:"):
				// http sink - would need to be handled by facade
				url := strings.TrimPrefix(sink, "http:")
				_ = url // placeholder for http sink creation
			}
		}
		cb.opts.AsyncBuffer = 0 // Reset to sync if sinks are specified
	}
	return cb
}

// BuildSmart creates a logger with the current configuration
func (cb *ConfigBuilder) BuildSmart(ctx context.Context) *core.CtxLogger {
	return core.NewCtxLogger(ctx, cb.Build())
}

// WithExtraData sets the extra data function from config
func (cb *ConfigBuilder) WithExtraData(fn core.GetExtraDataFunc) *ConfigBuilder {
	cb.opts.GetExtraData = fn
	return cb
}

// Build finalizes the LogOpts.
//
// Returns:
//   - *core.LogOpts: The built logging options.
func (cb *ConfigBuilder) Build() *core.LogOpts {
	return cb.opts
}
