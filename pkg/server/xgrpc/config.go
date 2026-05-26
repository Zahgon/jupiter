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

package xgrpc

import (
	"github.com/douyu/jupiter/pkg/xlog"
	"google.golang.org/grpc"
)

// Config ...
type Config struct {
	Name       string `json:"name"`
	Host       string `json:"host"`
	Port       int    `json:"port"`
	Deployment string `json:"deployment"`
	// Network network type, tcp4 by default
	Network string `json:"network" toml:"network"`
	// EnableAccessLog enable Access Interceptor, true by default
	EnableAccessLog bool
	// DisableTrace disable Trace Interceptor, false by default
	DisableTrace bool
	// DisableMetric disable Metric Interceptor, false by default
	DisableMetric bool
	// DisableSentinel disable Sentinel Interceptor, false by default
	DisableSentinel bool
	// SlowQueryThresholdInMilli, request will be colored if cost over this threshold value
	SlowQueryThresholdInMilli int64
	// ServiceAddress service address in registry info, default to 'Host:Port'
	ServiceAddress string
	// EnableTLS
	EnableTLS bool
	// CaFile
	CaFile string
	// CertFile
	CertFile string
	// PrivateFile
	PrivateFile string

	Labels map[string]string `json:"labels"`

	serverOptions      []grpc.ServerOption
	streamInterceptors []grpc.StreamServerInterceptor
	unaryInterceptors  []grpc.UnaryServerInterceptor

	logger *xlog.Logger
}

// StdConfig represents Standard gRPC Server config
// which will parse config by conf package,
// panic if no config key found in conf
func StdConfig(name string) *Config { _ = "STUB: not implemented"; return nil }

// RawConfig ...
func RawConfig(key string) *Config { _ = "STUB: not implemented"; return nil }

// DefaultConfig represents default config
// User should construct config base on DefaultConfig
func DefaultConfig() *Config { _ = "STUB: not implemented"; return nil }

// WithServerOption inject server option to grpc server
// User should not inject interceptor option, which is recommend by WithStreamInterceptor
// and WithUnaryInterceptor
func (config *Config) WithServerOption(options ...grpc.ServerOption) *Config {
	_ = "STUB: not implemented"
	return nil
}

// WithStreamInterceptor inject stream interceptors to server option
func (config *Config) WithStreamInterceptor(intes ...grpc.StreamServerInterceptor) *Config {
	_ = "STUB: not implemented"
	return nil
}

// WithUnaryInterceptor inject unary interceptors to server option
func (config *Config) WithUnaryInterceptor(intes ...grpc.UnaryServerInterceptor) *Config {
	_ = "STUB: not implemented"
	return nil
}

func (config *Config) MustBuild() *Server { _ = "STUB: not implemented"; return nil }

// Build ...
func (config *Config) Build() (*Server, error) {
	_ = "STUB: not implemented"
	return nil,

		// WithLogger ...
		nil
}

func (config *Config) WithLogger(logger *xlog.Logger) *Config {
	_ = "STUB: not implemented"
	return nil
}

// Address ...
func (config Config) Address() string { _ = "STUB: not implemented"; return "" }
