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

package rocketmq

import (
	"context"

	"github.com/apache/rocketmq-client-go/v2"
	"github.com/apache/rocketmq-client-go/v2/primitive"
)

type Producer struct {
	started bool

	rocketmq.Producer
	name string
	ProducerConfig
	interceptors []primitive.Interceptor
}

func StdNewProducer(name string) *Producer { _ = "STUB: not implemented"; return nil }

func (conf *ProducerConfig) Build() *Producer { _ = "STUB: not implemented"; return nil }

// 服务启动前先start

func (pc *Producer) Start() error { _ = "STUB: not implemented"; return nil }

// 兼容配置

// 进程退出时，producer不Close，避免消息发失败
// defers.Register(pc.Close)

// MustStart panics when error found.
func (pc *Producer) MustStart() { _ = "STUB: not implemented"; return }

func (pc *Producer) WithInterceptor(fs ...primitive.Interceptor) *Producer {
	_ = "STUB: not implemented"
	return nil
}

func (pc *Producer) Close() error { _ = "STUB: not implemented"; return nil }

// SendWithContext 发送消息
func (pc *Producer) SendWithContext(ctx context.Context, msg []byte) error {
	_ = "STUB: not implemented"
	return nil
}

// SendWithMsg 发送消息,可以自定义选择tag
func (pc *Producer) SendWithMsg(ctx context.Context, msg *primitive.Message) error {
	_ = "STUB: not implemented"
	return nil
}

// SendWithResult rocket mq 发送消息,可以自定义选择 tag 及返回结果
func (pc *Producer) SendWithResult(ctx context.Context, msg []byte, tag string) (*primitive.SendResult, error) {
	_ = "STUB: not implemented"
	return nil, nil
}

// SendMsg... 自定义消息格式
func (pc *Producer) SendMsg(ctx context.Context, msg *primitive.Message) (*primitive.SendResult, error) {
	_ = "STUB: not implemented"
	return nil, nil
}
