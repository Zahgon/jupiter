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

package tstore

import (
	"time"

	"github.com/aliyun/aliyun-tablestore-go-sdk/tablestore"
)

// Config ...
type (
	Config struct {
		Name string
		// Debug 开关
		Debug bool `toml:"debug" json:"debug"`
		// 指标采集开关
		EnableMetric bool `toml:"enableMetric" json:"enableMetric"`
		// 连接端点
		EndPoint string `toml:"endPoint" json:"endPoint"`
		// 实例
		Instance string `toml:"instance" json:"instance"`
		// accessKeyId
		AccessKeyId string `toml:"accessKeyId" json:"accessKeyId"`
		// accessKeySecret
		AccessKeySecret string `toml:"accessKeySecret" json:"accessKeySecret"`
		// 安全密钥
		SecurityToken string `toml:"securityToken" json:"securityToken"`
		// 重试次数
		RetryTimes uint `toml:"retryTimes" json:"retryTimes"`
		// 慢日志阈值
		SlowThreshold time.Duration `toml:"slowThreshold" json:"slowThreshold"`
		// 最大重试时间
		MaxRetryTime time.Duration `toml:"maxRetryTime" json:"maxRetryTime"`
		// 连接超时时间
		ConnectionTimeout time.Duration `toml:"connectionTimeout" json:"connectionTimeout"`
		// 请求超时时间
		RequestTimeout time.Duration `toml:"requestTimeout" json:"requestTimeout"`
		// 最大空闲连接数
		MaxIdleConnections int `toml:"maxIdleConnections" json:"maxIdleConnections"`
		// 访问日志开关
		EnableAccessLog bool `toml:"enableAccessLog" json:"enableAccessLog"`
	}
)

// StdConfig 返回标准配置
func StdConfig(name string) *Config { _ = "STUB: not implemented"; return nil }

// RawConfig jupiter.tablestore.demo
func RawConfig(key string) *Config { _ = "STUB: not implemented"; return nil }

// DefaultConfig 返回默认配置
func DefaultConfig() *Config { _ = "STUB: not implemented"; return nil }

func (config *Config) MustSingleton() *tablestore.TableStoreClient {
	_ = "STUB: not implemented"
	return nil
}

func (config *Config) MustBuild() *tablestore.TableStoreClient {
	_ = "STUB: not implemented"
	return nil
}
