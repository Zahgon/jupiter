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

package balancer

import (
	"sync"

	"github.com/smallnest/weighted"
	"google.golang.org/grpc/attributes"
	"google.golang.org/grpc/balancer"
	"google.golang.org/grpc/balancer/base"
)

const (
	// NameSmoothWeightRoundRobin ...
	NameSmoothWeightRoundRobin = "swr"
)

// PickerBuildInfo ...
type PickerBuildInfo struct {
	// ReadySCs is a map from all ready SubConns to the Addresses used to
	// create them.
	ReadySCs map[balancer.SubConn]base.SubConnInfo
	*attributes.Attributes
}

// PickerBuilder ...
type PickerBuilder interface {
	Build(info PickerBuildInfo) balancer.Picker
}

func init() {
	balancer.Register(
		NewBalancerBuilderV2(NameSmoothWeightRoundRobin, &swrPickerBuilder{}, base.Config{HealthCheck: true}),
	)
}

type swrPickerBuilder struct{}

// Build ...
func (s swrPickerBuilder) Build(info PickerBuildInfo) balancer.Picker {
	_ = "STUB: not implemented"
	return *new(balancer.Picker)
}

type swrPicker struct {
	readySCs map[balancer.SubConn]base.SubConnInfo
	mu       sync.Mutex
	// next         int
	buckets      *weighted.SW
	routeBuckets map[string]*weighted.SW
	*attributes.Attributes
}

func newSWRPicker(info PickerBuildInfo) *swrPicker { _ = "STUB: not implemented"; return nil }

// Pick ...
func (p *swrPicker) Pick(info balancer.PickInfo) (balancer.PickResult, error) {
	_ = "STUB: not implemented"
	return *new(balancer.PickResult), nil
}

// 根据URI进行流量分组路由

func (p *swrPicker) parseBuildInfo(info PickerBuildInfo) { _ = "STUB: not implemented"; return }

// todo(gorexlv): 分组

// 路由配置

// 基于Group的权重配置, 同一分组下的IP分配同一个权重值

// 基于Node IP的权重配置, 如果配置了对应Node，将会覆盖Group中配置的权重
