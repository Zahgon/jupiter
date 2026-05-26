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

package sentinel

import (
	"github.com/alibaba/sentinel-golang/core/flow"
	"github.com/alibaba/sentinel-golang/core/system"
	"github.com/alibaba/sentinel-golang/ext/datasource"
	clientv3 "go.etcd.io/etcd/client/v3"
)

type Config struct {
	Enable     bool   `toml:"enable"`
	Datasource string `toml:"datasource"`
	EtcdRawKey string `toml:"etcdRawKey"`
	// 熔断降级
	CbKey   string                `toml:"cbKey"`
	CbRules []*CircuitBreakerRule `toml:"cbRules"`
	// 流量控制
	FlowKey   string       `toml:"flowKey"`
	FlowRules []*flow.Rule `toml:"flowRules"`
	// 系统保护
	SystemKey   string         `toml:"systemKey"`
	SystemRules []*system.Rule `toml:"systemRules"`
}

func StdConfig() Config { _ = "STUB: not implemented"; return *new(Config) }

func RawConfig(key string) Config { _ = "STUB: not implemented"; return *new(Config) }

func DefaultConfig() Config { _ = "STUB: not implemented"; return *new(Config) }

// 熔断降级规则 /wsd-sentinel/{language}/{app}/{idc}/{env}/{ruleType}=${value}

// 流量控制规则 /wsd-sentinel/{language}/{app}/{idc}/{env}/{ruleType}=${value}

// 系统保护规则 /wsd-sentinel/{language}/{app}/{idc}/{env}/{ruleType}=${value}

func (e Config) exitHandler(entry *SentinelEntry, ctx *EntryContext) error {
	_ = "STUB: not implemented"
	return nil
}

func (c Config) Entry(resource string, opts ...EntryOption) (*SentinelEntry, *BlockError) {
	_ = "STUB: not implemented"
	return nil, nil
}

func (c Config) Build() error { _ = "STUB: not implemented"; return nil }

func (c Config) loadRules() { _ = "STUB: not implemented"; return }

func checkSrcComplianceJson(src []byte) (bool, error) { _ = "STUB: not implemented"; return false, nil }

func initRules(client *clientv3.Client, key string, h datasource.PropertyHandler) error {
	_ = "STUB: not implemented"
	return nil
}

func circuitBreakerRuleJsonArrayParser(src []byte) (interface{}, error) {
	_ = "STUB: not implemented"
	return nil, nil
}
