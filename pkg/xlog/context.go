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
	"context"
)

const (
	traceIDField = "trace_id"
)

type (
	defaultLoggerKey struct{}
	jupiterLoggerKey struct{}
)

func NewContext(ctx context.Context, l *Logger, traceID string) context.Context {
	_ = "STUB: not implemented"
	return *new(context.Context)
}

func newContextWithDefaultLogger(ctx context.Context, l *Logger, traceID string) context.Context {
	_ = "STUB: not implemented"
	return *new(context.Context)
}

func newContextWithJupiterLogger(ctx context.Context, l *Logger, traceID string) context.Context {
	_ = "STUB: not implemented"
	return *new(context.Context)
}

// Deprecated: use xlog.L instead
func FromContext(ctx context.Context) *Logger { _ = "STUB: not implemented"; return nil }

// default logger

func getDefaultLoggerFromContext(ctx context.Context) *Logger {
	_ = "STUB: not implemented"
	return nil
}

// default logger

func getJupiterLoggerFromContext(ctx context.Context) *Logger {
	_ = "STUB: not implemented"
	return nil
}

// jupiter logger
