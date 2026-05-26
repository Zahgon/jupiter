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

package framework

import (
	"time"

	"github.com/douyu/jupiter/pkg/client/redis"
)

type RedisTestCase struct {
	Conf     *redis.Config
	Args     []interface{}
	Timeout  time.Duration
	OnMaster bool

	ExpectError  error
	ExpectResult interface{}
}

// RunRedisTestCase runs a test case against the given handler.
func RunRedisTestCase(rtc RedisTestCase) { _ = "STUB: not implemented"; return }
