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

package xgoframe

import (
	"time"

	"github.com/douyu/jupiter/pkg/xlog"
	"github.com/gogf/gf/net/ghttp"
)

// recoveryMiddleware handles panic recovery
func recoveryMiddleware(logger *xlog.Logger) ghttp.HandlerFunc {
	_ = "STUB: not implemented"
	return *new(ghttp.HandlerFunc)
}

// slowLogMiddleware logs slow requests
func slowLogMiddleware(logger *xlog.Logger, slowThreshold time.Duration) ghttp.HandlerFunc {
	_ = "STUB: not implemented"
	return *new(ghttp.HandlerFunc)
}

func metricServerInterceptor() ghttp.HandlerFunc {
	_ = "STUB: not implemented"
	return *new(ghttp.HandlerFunc)
}

func traceServerInterceptor() ghttp.HandlerFunc {
	_ = "STUB: not implemented"
	return *new(ghttp.HandlerFunc)
}
