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

package grpc

import (
	"time"

	"github.com/douyu/jupiter/pkg/xlog"
	"google.golang.org/grpc"
	"google.golang.org/grpc/keepalive"
)

// Config ...
type Config struct {
	Name           string // config's name
	BalancerName   string
	Addr           string
	DialTimeout    time.Duration
	ReadTimeout    time.Duration
	KeepAlive      *keepalive.ClientParameters
	RegistryConfig string

	logger      *xlog.Logger
	dialOptions []grpc.DialOption

	SlowThreshold time.Duration

	Debug                      bool
	DisableSentinelInterceptor bool
	DisableTraceInterceptor    bool
	DisableAidInterceptor      bool
	DisableTimeoutInterceptor  bool
	DisableMetricInterceptor   bool
	DisableAccessInterceptor   bool
	AccessInterceptorLevel     string
}

// DefaultConfig ...
func DefaultConfig() *Config { _ = "STUB: not implemented"; return nil }

// round robin by default

// StdConfig ...
func StdConfig(name string) *Config { _ = "STUB: not implemented"; return nil }

// RawConfig ...
func RawConfig(key string) *Config { _ = "STUB: not implemented"; return nil }

// WithLogger ...
func (config *Config) WithLogger(logger *xlog.Logger) *Config {
	_ = "STUB: not implemented"
	return nil
}

// WithDialOption ...
func (config *Config) WithDialOption(opts ...grpc.DialOption) *Config {
	_ = "STUB: not implemented"
	return nil
}

// Build ...
func (config *Config) Build() (*grpc.ClientConn, error) { _ = "STUB: not implemented"; return nil, nil }

// Singleton returns a singleton client conn.
func (config *Config) Singleton() (*grpc.ClientConn, error) {
	_ = "STUB: not implemented"
	return nil, nil
}

// MustBuild panics when error found.
func (config *Config) MustBuild() *grpc.ClientConn { _ = "STUB: not implemented"; return nil }

// MustSingleton panics when error found.
func (config *Config) MustSingleton() *grpc.ClientConn { _ = "STUB: not implemented"; return nil }
