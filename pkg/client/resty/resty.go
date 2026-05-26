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

package resty

import (
	"errors"
	"time"

	"github.com/go-resty/resty/v2"
	"go.uber.org/zap"
)

var errSlowCommand = errors.New("http resty slow command")

// Client ...
type Client = resty.Client

// Config ...
type (
	// Config options
	Config struct {
		// Debug 开关
		Debug bool `json:"debug" toml:"debug"` // debug开关
		// 指标采集开关
		EnableMetric bool `json:"enableMetric" toml:"enableMetric"` // 指标采集开关
		// 链路追踪开关
		EnableTrace bool `json:"enableTrace" toml:"enableTrace"` // 链路开关
		// 失败重试次数
		RetryCount int `json:"retryCount" toml:"retryCount"` // 重试次数
		// 失败重试的间隔时间
		RetryWaitTime time.Duration `json:"retryWaitTime" toml:"retryWaitTime"` // 重试间隔时间
		// 失败重试的最贱等待时间
		RetryMaxWaitTime time.Duration `json:"retryMaxWaitTime" toml:"retryMaxWaitTime"` // 重试最大间隔时间
		// 目标服务地址
		Addr string `json:"addr" toml:"addr"` // 目标地址
		// 请求超时时间
		Timeout time.Duration `json:"timeout" toml:"timeout" `
		// 收到响应以后是否立即关闭连接
		CloseConnection bool `json:"closeConnection" toml:"closeConnection" `
		// 慢日志阈值
		SlowThreshold time.Duration `json:"slowThreshold" toml:"slowThreshold"` // slowlog 时间阈
		// 访问日志开关
		EnableAccessLog bool `json:"enableAccessLog" toml:"enableAccessLog"`
		// 熔断降级
		EnableSentinel bool `json:"enableSentinel" toml:"enableSentinel"`
		// 重试
		RetryCondition resty.RetryConditionFunc `json:"-" toml:"-"`
		// 日志
		logger *zap.Logger
		// 配置名称
		Name string `json:"name"`
	}
)

// StdConfig 返回标准配置
func StdConfig(name string) *Config { _ = "STUB: not implemented"; return nil }

// RawConfig 返回配置
func RawConfig(key string) *Config { _ = "STUB: not implemented"; return nil }

// DefaultConfig 返回默认配置
func DefaultConfig() *Config { _ = "STUB: not implemented"; return nil }

func (config *Config) Build() (*resty.Client, error) { _ = "STUB: not implemented"; return nil, nil }

// 慢日志

// Singleton returns a singleton client conn.
func (config *Config) Singleton() (*Client, error) { _ = "STUB: not implemented"; return nil, nil }

// MustBuild panics when error found.
func (c *Config) MustBuild() *resty.Client { _ = "STUB: not implemented"; return nil }

// MustSingleton panics when error found.
func (config *Config) MustSingleton() *Client { _ = "STUB: not implemented"; return nil }
