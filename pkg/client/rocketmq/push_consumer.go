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

package rocketmq

import (
	"context"

	"github.com/apache/rocketmq-client-go/v2"
	"github.com/apache/rocketmq-client-go/v2/consumer"
	"github.com/apache/rocketmq-client-go/v2/primitive"
	"github.com/juju/ratelimit"
)

type PushConsumer struct {
	rocketmq.PushConsumer
	name string
	PushConsumerConfig

	subscribers  map[string]func(context.Context, ...*primitive.MessageExt) (consumer.ConsumeResult, error)
	interceptors []primitive.Interceptor
	bucket       *ratelimit.Bucket
	started      bool
}

func (conf *PushConsumerConfig) Build() *PushConsumer { _ = "STUB: not implemented"; return nil }

// 服务启动前先start

func (cc *PushConsumer) Close() { _ = "STUB: not implemented"; return }

func (cc *PushConsumer) WithInterceptor(fs ...primitive.Interceptor) *PushConsumer {
	_ = "STUB: not implemented"
	return nil
}

func (cc *PushConsumer) RegisterSingleMessage(f func(context.Context, *primitive.MessageExt) error) *PushConsumer {
	_ = "STUB: not implemented"
	return nil
}

// the recover to prevent panic from causing the coroutine to exit when processing msg.

func (cc *PushConsumer) RegisterBatchMessage(f func(context.Context, ...*primitive.MessageExt) error) *PushConsumer {
	_ = "STUB: not implemented"
	return nil
}

// the recover to prevent panic from causing the coroutine to exit when processing msg.

func (cc *PushConsumer) Start() error { _ = "STUB: not implemented"; return nil }

// 增加广播模式

// 初始化 PushConsumer

// 在应用退出的时候，保证注销

// MustStart panics when error found.
func (cc *PushConsumer) MustStart() { _ = "STUB: not implemented"; return }
