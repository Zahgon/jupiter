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

package etcdv3

import (
	"time"

	"github.com/douyu/jupiter/pkg/client/etcdv3"
	"github.com/douyu/jupiter/pkg/registry"
	"github.com/douyu/jupiter/pkg/xlog"
)

// StdConfig ...
func StdConfig(name string) *Config { _ = "STUB: not implemented"; return nil }

// RawConfig ...
func RawConfig(key string) *Config { _ = "STUB: not implemented"; return nil }

// 解析最外层配置

// 解析嵌套配置

// DefaultConfig ...
func DefaultConfig() *Config { _ = "STUB: not implemented"; return nil }

// Config ...
type Config struct {
	*etcdv3.Config
	ReadTimeout time.Duration
	ConfigKey   string
	Prefix      string
	ServiceTTL  time.Duration
	logger      *xlog.Logger
}

// Build ...
func (config Config) Build() (registry.Registry, error) {
	_ = "STUB: not implemented"
	return *new(registry.Registry), nil
}

func (config Config) MustBuild() registry.Registry {
	_ = "STUB: not implemented"
	return *new(registry.Registry)
}

func (config *Config) Singleton() (registry.Registry, error) {
	_ = "STUB: not implemented"
	return *new(registry.Registry), nil
}

func (config *Config) MustSingleton() registry.Registry {
	_ = "STUB: not implemented"
	return *new(registry.Registry)
}
