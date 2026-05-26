package otelgrpc

import (
	"go.opentelemetry.io/otel/trace"
)

type Config struct {
	Name     string
	Endpoint string
	Sampler  float64
}

// RawConfig ...
func RawConfig(key string) *Config { _ = "STUB: not implemented"; return nil }

// DefaultConfig ...
func DefaultConfig() *Config { _ = "STUB: not implemented"; return nil }

// Build ...
func (config *Config) Build() trace.TracerProvider {
	_ = "STUB: not implemented"
	return *new(trace.TracerProvider)
}

// Set up a trace exporter

// Set the sampling rate based on the parent span to 100%

// Always be sure to batch in production.

// Record information about this application in an Resource.
