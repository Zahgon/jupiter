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

package server

import (
	"context"

	"github.com/douyu/jupiter/pkg/core/constant"
)

type Option func(c *ServiceInfo)

// ConfigInfo ServiceConfigurator represents service configurator
type ConfigInfo struct {
	Routes []Route
}

// ServiceInfo represents service info
type ServiceInfo struct {
	Name     string               `json:"name"`
	AppID    string               `json:"appId"`
	Scheme   string               `json:"scheme"`
	Address  string               `json:"address"`
	Weight   float64              `json:"weight"`
	Enable   bool                 `json:"enable"`
	Healthy  bool                 `json:"healthy"`
	Metadata map[string]string    `json:"metadata"`
	Region   string               `json:"region"`
	Zone     string               `json:"zone"`
	Kind     constant.ServiceKind `json:"kind"`
	Version  string               `json:"version"`
	Mode     string               `json:"mode"`
	Hostname string               `json:"hostname"`
	// Deployment 部署组: 不同组的流量隔离
	// 比如某些服务给内部调用和第三方调用，可以配置不同的deployment,进行流量隔离
	Deployment string `json:"deployment"`
	// Group 流量组: 流量在Group之间进行负载均衡
	Group string `json:"group"`
}

// RegistryName returns the registry name of the service
func (s *ServiceInfo) RegistryName() string { _ = "STUB: not implemented"; return "" }

func (s *ServiceInfo) ServicePrefix() string { _ = "STUB: not implemented"; return "" }

// Label ...
func (si ServiceInfo) Label() string { _ = "STUB: not implemented"; return "" }

// Equal allows the values to be compared by Attributes.Equal, this change is in order
// to fit the change in grpc-go:
// attributes: add Equal method; resolver: add AddressMap and State.BalancerAttributes (#4855)
func (si ServiceInfo) Equal(o interface{}) bool { _ = "STUB: not implemented"; return false }

// Server ...
type Server interface {
	Serve() error
	Stop() error
	GracefulStop(ctx context.Context) error
	Info() *ServiceInfo
	Healthz() bool
}

// Route ...
type Route struct {
	// 权重组，按照
	WeightGroups []WeightGroup
	// 方法名
	Method string
}

// WeightGroup ...
type WeightGroup struct {
	Group  string
	Weight int
}

func ApplyOptions(options ...Option) ServiceInfo {
	_ = "STUB: not implemented"
	return *new(ServiceInfo)
}

func WithMetaData(key, value string) Option { _ = "STUB: not implemented"; return *new(Option) }

func WithScheme(scheme string) Option { _ = "STUB: not implemented"; return *new(Option) }

func WithAddress(address string) Option { _ = "STUB: not implemented"; return *new(Option) }

func WithKind(kind constant.ServiceKind) Option { _ = "STUB: not implemented"; return *new(Option) }

func defaultServiceInfo() ServiceInfo { _ = "STUB: not implemented"; return *new(ServiceInfo) }
