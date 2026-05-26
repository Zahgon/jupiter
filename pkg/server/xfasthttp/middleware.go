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

package xfasthttp

import (
	"time"

	"github.com/valyala/fasthttp"
)

type Middleware func(h fasthttp.RequestHandler) fasthttp.RequestHandler

// recoveryMiddleware handles panic recovery
func recoveryMiddleware(c *Config) Middleware { _ = "STUB: not implemented"; return *new(Middleware) }

// slowLogMiddleware logs slow requests
func slowLogMiddleware(c *Config, slowThreshold time.Duration) Middleware {
	_ = "STUB: not implemented"
	return *new(Middleware)
}
