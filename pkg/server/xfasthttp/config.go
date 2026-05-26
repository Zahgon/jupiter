// Copyright 2022 Douyu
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

package xfasthttp

import (
	"github.com/douyu/jupiter/pkg/xlog"
)

// ModName named a mod
const ModName = "server.fasthttp"

// Config HTTP config
type Config struct {
	Host              string
	Port              int
	Deployment        string
	Debug             bool
	DisableMetric     bool
	DisableTrace      bool
	DisablePrintStack bool
	// ServiceAddress service address in registry info, default to 'Host:Port'
	ServiceAddress string
	CertFile       string
	PrivateFile    string
	EnableTLS      bool

	SlowQueryThresholdInMilli int64
	ReadBufferSize            int
	WriteBufferSize           int
	ReduceMemoryUsage         bool
	Concurrency               int

	logger *xlog.Logger
}

// DefaultConfig ...
func DefaultConfig() *Config { _ = "STUB: not implemented"; return nil }

// 500ms
// 1KB
// 1KB

// StdConfig Jupiter Standard HTTP Server config
func StdConfig(name string) *Config { _ = "STUB: not implemented"; return nil }

// RawConfig ...
func RawConfig(key string) *Config { _ = "STUB: not implemented"; return nil }

// WithLogger ...
func (config *Config) WithLogger(logger *xlog.Logger) *Config {
	_ = "STUB: not implemented"
	return nil
}

// WithHost ...
func (config *Config) WithHost(host string) *Config { _ = "STUB: not implemented"; return nil }

// WithPort ...
func (config *Config) WithPort(port int) *Config { _ = "STUB: not implemented"; return nil }

func (config *Config) MustBuild() *Server { _ = "STUB: not implemented"; return nil }

// Build create server instance, then initialize it with necessary interceptor
func (config *Config) Build() (*Server, error) { _ = "STUB: not implemented"; return nil, nil }

// Address ...
func (config *Config) Address() string { _ = "STUB: not implemented"; return "" }
