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

package metric

import (
	"github.com/prometheus/client_golang/prometheus"
)

// CounterVecOpts ...
type CounterVecOpts struct {
	Namespace string
	Subsystem string
	Name      string
	Help      string
	Labels    []string
}

// Build ...
func (opts CounterVecOpts) Build() *counterVec { _ = "STUB: not implemented"; return nil }

// NewCounterVec ...
func NewCounterVec(name string, labels []string) *counterVec { _ = "STUB: not implemented"; return nil }

type counterVec struct {
	*prometheus.CounterVec
}

// Inc ...
func (counter *counterVec) Inc(labels ...string) { _ = "STUB: not implemented"; return }

// Add ...
func (counter *counterVec) Add(v float64, labels ...string) { _ = "STUB: not implemented"; return }
