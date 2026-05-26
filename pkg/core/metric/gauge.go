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

// GaugeVecOpts ...
type GaugeVecOpts struct {
	Namespace string
	Subsystem string
	Name      string
	Help      string
	Labels    []string
}

type gaugeVec struct {
	*prometheus.GaugeVec
}

// Build ...
func (opts GaugeVecOpts) Build() *gaugeVec { _ = "STUB: not implemented"; return nil }

// NewGaugeVec ...
func NewGaugeVec(name string, labels []string) *gaugeVec { _ = "STUB: not implemented"; return nil }

// Inc ...
func (gv *gaugeVec) Inc(labels ...string) { _ = "STUB: not implemented"; return }

// Add ...
func (gv *gaugeVec) Add(v float64, labels ...string) { _ = "STUB: not implemented"; return }

// Set ...
func (gv *gaugeVec) Set(v float64, labels ...string) { _ = "STUB: not implemented"; return }
