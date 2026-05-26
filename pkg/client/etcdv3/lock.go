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

package etcdv3

import (
	"time"

	"go.etcd.io/etcd/client/v3/concurrency"
)

// Mutex ...
type Mutex struct {
	s *concurrency.Session
	m *concurrency.Mutex
}

// NewMutex ...
func (client *Client) NewMutex(key string, opts ...concurrency.SessionOption) (mutex *Mutex, err error) {
	_ = "STUB: not implemented"

	// 默认session ttl = 60s
	return nil, nil
}

// Lock ...
func (mutex *Mutex) Lock(timeout time.Duration) (err error) { _ = "STUB: not implemented"; return nil }

// TryLock ...
func (mutex *Mutex) TryLock(timeout time.Duration) (err error) {
	_ = "STUB: not implemented"
	return nil
}

// Unlock ...
func (mutex *Mutex) Unlock() (err error) { _ = "STUB: not implemented"; return nil }
