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

package xlog

import (
	"log"
	"time"

	"github.com/douyu/jupiter/pkg/conf"
	"github.com/douyu/jupiter/pkg/core/constant"
	"go.uber.org/zap"
	"go.uber.org/zap/zapcore"
)

func init() {
	conf.OnLoaded(func(c *conf.Configuration) {
		prefix := constant.GetConfigPrefix()
		// compatible with app.logger
		if conf.Get("app.logger") != nil {
			prefix = "app"
		}

		log.Print("hook config, init loggers")

		key := prefix + ".logger.default"
		log.Printf("reload default logger with configKey: %s", key)
		SetDefault(RawConfig(key).Build())

		key = prefix + ".logger.jupiter"
		log.Printf("reload jupiter logger with configKey: %s", key)
		SetJupiter(jupiterConfig(prefix).Build())
	})
}

// Config ...
type Config struct {
	// Dir 日志输出目录
	Dir string
	// Name 日志文件名称
	Name string
	// Level 日志初始等级
	Level string
	// 日志初始化字段
	Fields []zap.Field
	// 是否添加调用者信息
	AddCaller bool
	// 日志前缀
	Prefix string
	// 日志输出文件最大长度，超过改值则截断
	MaxSize   int
	MaxAge    int
	MaxBackup int
	// 日志磁盘刷盘间隔
	Interval      time.Duration
	CallerSkip    int
	Async         bool
	Queue         bool
	QueueSleep    time.Duration
	Core          zapcore.Core
	Debug         bool
	EncoderConfig *zapcore.EncoderConfig
	configKey     string
}

// Filename ...
func (config *Config) Filename() string { _ = "STUB: not implemented"; return "" }

// RawConfig ...
func RawConfig(key string) *Config { _ = "STUB: not implemented"; return nil }

// StdConfig Jupiter Standard logger config
func StdConfig(prefix, name string) *Config { _ = "STUB: not implemented"; return nil }

// DefaultConfig for application.
func DefaultConfig() *Config { _ = "STUB: not implemented"; return nil }

// 500M
// 1 day
// 10 backup

// jupiterConfig for framework.
func jupiterConfig(prefix string) *Config { _ = "STUB: not implemented"; return nil }

// Build ...
func (config Config) Build() *Logger { _ = "STUB: not implemented"; return nil }
