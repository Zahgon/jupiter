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

	"github.com/douyu/jupiter/pkg/flag"
	"github.com/douyu/jupiter/pkg/xlog"
)

// Config ...
type (
	Config struct {
		Name      string   `json:"name"`
		Endpoints []string `json:"endpoints"`
		CertFile  string   `json:"certFile"`
		KeyFile   string   `json:"keyFile"`
		CaCert    string   `json:"caCert"`
		BasicAuth bool     `json:"basicAuth"`
		UserName  string   `json:"userName"`
		Password  string   `json:"-"`
		// 连接超时时间
		ConnectTimeout time.Duration `json:"connectTimeout"`
		Secure         bool          `json:"secure"`
		// 自动同步member list的间隔
		AutoSyncInterval time.Duration `json:"autoAsyncInterval"`
		TTL              int           // 单位：s
		EnableTrace      bool          `json:"enableTrace" toml:"enableTrace"`

		logger *xlog.Logger
	}
)

func (config *Config) BindFlags(fs *flag.FlagSet) { _ = "STUB: not implemented"; return }

// DefaultConfig 返回默认配置
func DefaultConfig() *Config { _ = "STUB: not implemented"; return nil }

// StdConfig ...
func StdConfig(name string) *Config { _ = "STUB: not implemented"; return nil }

// RawConfig ...
func RawConfig(key string) *Config { _ = "STUB: not implemented"; return nil }

// WithLogger ...
func (config *Config) WithLogger(logger *xlog.Logger) *Config {
	_ = "STUB: not implemented"
	return nil
}

// Build ...
func (config *Config) Build() (*Client, error) {
	_ = "STUB: not implemented"
	return nil,

		// Singleton returns a singleton client conn.
		nil
}

func (config *Config) Singleton() (*Client, error) { _ = "STUB: not implemented"; return nil, nil }

// MustBuild panics when error found.
func (config *Config) MustBuild() *Client { _ = "STUB: not implemented"; return nil }

// MustSingleton panics when error found.
func (config *Config) MustSingleton() *Client { _ = "STUB: not implemented"; return nil }
