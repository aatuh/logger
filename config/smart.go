package config

import (
	"os"

	"github.com/aatuh/logger/v2/format"
)

// SmartConfigBuilder provides intelligent defaults with environment variable support
type SmartConfigBuilder struct {
	*ConfigBuilder
}

// NewSmartConfigBuilder creates a smart config builder with intelligent defaults
func NewSmartConfigBuilder() *SmartConfigBuilder {
	return &SmartConfigBuilder{
		ConfigBuilder: FromEnv("LOG_"),
	}
}

// WithSmartDefaults applies intelligent defaults based on environment.
//
// Returns:
//   - *SmartConfigBuilder: The builder for method chaining.
func (scb *SmartConfigBuilder) WithSmartDefaults() *SmartConfigBuilder {
	// Detect if we're in a container/CI environment
	if os.Getenv("CI") != "" || os.Getenv("DOCKER") != "" {
		// In CI/container: prefer JSON, no colors, async
		scb.opts.Formatter = &format.JSONFormatter{Compact: true}
		scb.opts.AnsiCodes = false
		scb.opts.AsyncBuffer = 1000
	} else if os.Getenv("NO_COLOR") != "" {
		// User explicitly disabled colors
		scb.opts.AnsiCodes = false
	} else {
		// Development environment: prefer console, colors, sync
		scb.opts.Formatter = &format.ConsoleFormatter{}
		scb.opts.AnsiCodes = true // Will be overridden by ShouldUseANSI() in facade
		scb.opts.AsyncBuffer = 0
	}

	return scb
}

// WithEnvironmentDetection detects the environment and applies appropriate defaults.
//
// Returns:
//   - *SmartConfigBuilder: The builder for method chaining.
func (scb *SmartConfigBuilder) WithEnvironmentDetection() *SmartConfigBuilder {
	// Check for common environment indicators
	if os.Getenv("KUBERNETES_SERVICE_HOST") != "" {
		// Kubernetes environment
		scb.opts.Formatter = &format.JSONFormatter{Compact: true}
		scb.opts.AnsiCodes = false
		scb.opts.AsyncBuffer = 1000
	} else if os.Getenv("AWS_LAMBDA_FUNCTION_NAME") != "" {
		// AWS Lambda
		scb.opts.Formatter = &format.JSONFormatter{Compact: true}
		scb.opts.AnsiCodes = false
		scb.opts.AsyncBuffer = 0
	} else if os.Getenv("GOOGLE_CLOUD_PROJECT") != "" {
		// Google Cloud
		scb.opts.Formatter = &format.GCPFormatter{}
		scb.opts.AnsiCodes = false
		scb.opts.AsyncBuffer = 1000
	} else if os.Getenv("ECS_CONTAINER_METADATA_URI") != "" {
		// AWS ECS
		scb.opts.Formatter = &format.ECSFormatter{}
		scb.opts.AnsiCodes = false
		scb.opts.AsyncBuffer = 1000
	}
	return scb
}
