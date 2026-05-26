// Copyright 2020 Douyu
//
// Licensed under the Apache License, Version 2.0 (the "License");
// you may not use this file except in compliance with the License.
// You may obtain a copy of the License at
//
//     http://www.apache.org/licenses/LICENSE-2.0
//
// Unless required by applicable law or agreed to in writing, software
// distributed under the License is distributed on an "AS IS" BASIS,
// WITHOUT WARRANTIES OR CONDITIONS OF ANY KIND, either express or implied.
// See the License for the specific language governing permissions and
// limitations under the License.

package jaeger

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
	// Create the Jaeger exporter
	return *new(trace.TracerProvider)
}

// Set the sampling rate based on the parent span to 100%

// Always be sure to batch in production.

// Record information about this application in an Resource.
