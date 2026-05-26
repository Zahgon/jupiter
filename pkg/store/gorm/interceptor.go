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

package gorm

import (
	"errors"

	"gorm.io/gorm"
)

type (
	Handler     func(*gorm.DB)
	Interceptor func(dsn *DSN, op string, options *Config, next Handler) Handler
)

var errSlowCommand = errors.New("mysql slow command")

func metricInterceptor() Interceptor { _ = "STUB: not implemented"; return *new(Interceptor) }

// error metric

func logSQL(sql string, args []interface{}, containArgs bool) string {
	_ = "STUB: not implemented"
	return ""
}

func traceInterceptor() Interceptor { _ = "STUB: not implemented"; return *new(Interceptor) }

func sentinelInterceptor() Interceptor { _ = "STUB: not implemented"; return *new(Interceptor) }
