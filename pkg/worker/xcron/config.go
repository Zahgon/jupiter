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

package xcron

import (
	"time"

	"github.com/douyu/jupiter/pkg/client/etcdv3"
	"github.com/douyu/jupiter/pkg/xlog"
	"github.com/robfig/cron/v3"
	"go.uber.org/zap"
)

// StdConfig ...
func StdConfig(name string) Config { _ = "STUB: not implemented"; return *new(Config) }

// RawConfig ...
func RawConfig(key string) Config { _ = "STUB: not implemented"; return *new(Config) }

// DefaultConfig ...
func DefaultConfig() Config { _ = "STUB: not implemented"; return *new(Config) }

// skip

// Config ...
type Config struct {
	WithSeconds     bool
	ConcurrentDelay int
	ImmediatelyRun  bool

	wrappers []JobWrapper
	logger   *xlog.Logger
	parser   cron.Parser

	// Distributed task
	DistributedTask bool

	WaitLockTime time.Duration
	*etcdv3.Config
	client *etcdv3.Client
}

// WithChain ...
func (config *Config) WithChain(wrappers ...JobWrapper) Config {
	_ = "STUB: not implemented"
	return *new(Config)
}

// WithLogger ...
func (config *Config) WithLogger(logger *xlog.Logger) Config {
	_ = "STUB: not implemented"
	return *new(Config)
}

// WithParser ...
func (config *Config) WithParser(parser Parser) Config {
	_ = "STUB: not implemented"
	return *new(Config)
}

// Build ...
func (config Config) Build() *Cron { _ = "STUB: not implemented"; return nil }

// default parser

// 延迟

// 跳过

// 默认不延迟也不跳过

// 创建 Etcd Lock

func newETCDXcron(config *Config) { _ = "STUB: not implemented"; return }

type wrappedLogger struct {
	*zap.SugaredLogger
}

// Info logs routine messages about cron's operation.
func (wl *wrappedLogger) Info(msg string, keysAndValues ...interface{}) {
	_ = "STUB: not implemented"
	return
}

// Error logs an error condition.
func (wl *wrappedLogger) Error(err error, msg string, keysAndValues ...interface{}) {
	_ = "STUB: not implemented"
	return
}

type wrappedJob struct {
	NamedJob
	logger *xlog.Logger

	distributedTask bool
	waitLockTime    time.Duration
	leaseTTL        int
	client          *etcdv3.Client
}

const (
	// 任务锁
	WorkerLockDir       = "/xcron/lock/"
	DefaultTTL          = 60   // default set
	DefaultWaitLockTime = 1000 // ms
)

// Run ...
func (wj wrappedJob) Run() { _ = "STUB: not implemented"; return }

// 阻塞等待直到waitLockTime timeout

//nolint: errcheck

func (wj wrappedJob) run() (err error) { _ = "STUB: not implemented"; return nil }
