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

package elect

import (
	"github.com/douyu/jupiter/pkg/core/component"
)

var _ component.Manager = &electorComponent{}

type electorComponent struct {
	components    []component.Component
	leaderElector LeaderElector
}

func NewComponent() *electorComponent { _ = "STUB: not implemented"; return nil }

func (e *electorComponent) Start(stop <-chan struct{}) error { _ = "STUB: not implemented"; return nil }

func (e *electorComponent) AddComponent(components ...component.Component) error {
	_ = "STUB: not implemented"
	return nil
}

func (e *electorComponent) ShouldBeLeader() bool { _ = "STUB: not implemented"; return false }

func (e *electorComponent) startNonLeaderComponents(stop <-chan struct{}, errCh chan error) {
	_ = "STUB: not implemented"
	return
}

func (e *electorComponent) startLeaderComponents(stop <-chan struct{}, errCh chan error) {
	_ = "STUB: not implemented"
	return
}
