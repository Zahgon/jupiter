// Copyright 2021 rex lv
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

package pgelector

import (
	"time"

	"cirello.io/pglock"
	"github.com/douyu/jupiter/pkg/core/elect"
	"github.com/douyu/jupiter/pkg/xlog"
)

var _logger = xlog.Jupiter().With(xlog.FieldMod("pgelector"))

// postgresLeaderElector implements leader election using PostgreSQL DB.
// pglock does not rely on timestamps, which eliminates the problem of clock skews, but the cost is that first leader election can happen only after lease duration
// pglock does optimistic locking under the hood, the alternative would be to use pg_advisory_lock
type postgresLeaderElector struct {
	leader      int32
	lockClient  *pglock.Client
	callbacks   []elect.LeaderElectCallback
	lockName    string
	backoffTime time.Duration
}

var _ elect.LeaderElector = &postgresLeaderElector{}

func New(lockClient *pglock.Client, lockName string, backoffTime time.Duration) elect.LeaderElector {
	_ = "STUB: not implemented"
	return *new(elect.LeaderElector)
}

func (p *postgresLeaderElector) Start(stop <-chan struct{}) { _ = "STUB: not implemented"; return }

// _logger.Info("Leader Elector stopped")

func (p *postgresLeaderElector) leaderAcquired() { _ = "STUB: not implemented"; return }

func (p *postgresLeaderElector) leaderLost() { _ = "STUB: not implemented"; return }

func (p *postgresLeaderElector) AddCallbacks(callbacks ...elect.LeaderElectCallback) {
	_ = "STUB: not implemented"
	return
}

func (p *postgresLeaderElector) setLeader(leader bool) { _ = "STUB: not implemented"; return }

func (p *postgresLeaderElector) IsLeader() bool { _ = "STUB: not implemented"; return false }
