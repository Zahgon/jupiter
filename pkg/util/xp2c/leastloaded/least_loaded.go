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

package leastloaded

import (
	"math/rand"
	"sync"

	"github.com/douyu/jupiter/pkg/util/xp2c"
	"google.golang.org/grpc/balancer"
)

type leastLoadedNode struct {
	item     interface{}
	inflight int64
}

type leastLoaded struct {
	items []*leastLoadedNode
	mu    sync.Mutex
	rand  *rand.Rand
}

func New() xp2c.P2c { _ = "STUB: not implemented"; return *new(xp2c.P2c) }

func (p *leastLoaded) Add(item interface{}) { _ = "STUB: not implemented"; return }

func (p *leastLoaded) Next() (interface{}, func(balancer.DoneInfo)) {
	_ = "STUB: not implemented"
	return nil, nil
}

// rand needs lock

// choose the least loaded item based on inflight
