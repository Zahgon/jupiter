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
	"time"

	"go.uber.org/zap"
	"go.uber.org/zap/zapcore"
)

// Func ...
type (
	Field  = zap.Field
	Level  = zapcore.Level
	Logger = zap.Logger
	Option = zap.Option
)

var (
	// String ...
	String = zap.String
	// Any ...
	Any = zap.Any
	// Int64 ...
	Int64 = zap.Int64
	// Int ...
	Int = zap.Int
	// Int32 ...
	Int32 = zap.Int32
	// Uint ...
	Uint = zap.Uint
	// Duration ...
	Duration = zap.Duration
	// Durationp ...
	Durationp = zap.Durationp
	// Object ...
	Object = zap.Object
	// Namespace ...
	Namespace = zap.Namespace
	// Reflect ...
	Reflect = zap.Reflect
	// Skip ...
	Skip = zap.Skip()
	// ByteString ...
	ByteString = zap.ByteString
)

const (
	// defaultBufferSize sizes the buffer associated with each WriterSync.
	defaultBufferSize = 256 * 1024

	// defaultFlushInterval means the default flush interval
	defaultFlushInterval = 5 * time.Second
)

// defaultLogger is default logger for biz
// stdLogger is logger for std
// jupiterLogger is logger for jupiter framework
var defaultLogger, stdLogger, jupiterLogger *Logger

func init() {
	SetDefault(Config{
		Name:  "default",
		Debug: true,
	}.Build())

	SetJupiter(Config{
		Name:  "jupiter",
		Debug: true,
	}.Build())
}

func newLogger(config *Config) *zap.Logger { _ = "STUB: not implemented"; return nil }

// encoderConfig := defaultZapConfig()
// if config.Debug {
// 	encoderConfig = defaultDebugConfig()
// }

// DefaultZapConfig ...
func DefaultZapConfig() *zapcore.EncoderConfig { _ = "STUB: not implemented"; return nil }

// DebugEncodeLevel ...
func DebugEncodeLevel(lv zapcore.Level, enc zapcore.PrimitiveArrayEncoder) {
	_ = "STUB: not implemented"
	return
}

func timeEncoder(t time.Time, enc zapcore.PrimitiveArrayEncoder) { _ = "STUB: not implemented"; return }
