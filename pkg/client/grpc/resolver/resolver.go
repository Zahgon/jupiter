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

package resolver

import (
	"google.golang.org/grpc/resolver"
)

// NewEtcdBuilder returns a new etcdv3 resolver builder.
func NewEtcdBuilder(name string, registryConfig string) resolver.Builder {
	_ = "STUB: not implemented"
	return *new(resolver.Builder)
}

type baseBuilder struct {
	name string

	registryConfig string
}

// Build ...
func (b *baseBuilder) Build(target resolver.Target, cc resolver.ClientConn, opts resolver.BuildOptions) (resolver.Resolver, error) {
	_ = "STUB: not implemented"
	return *new(resolver.Resolver), nil
}

// 路由配置
// 服务提供方元信息
// 服务消费方配置信息,

// Scheme ...
func (b baseBuilder) Scheme() string { _ = "STUB: not implemented"; return "" }

type baseResolver struct {
	stop chan struct{}
}

// ResolveNow ...
func (b *baseResolver) ResolveNow(options resolver.ResolveNowOptions) {
	_ = "STUB: not implemented"

	// Close ...
	return
}

func (b *baseResolver) Close() { _ = "STUB: not implemented"; return }
