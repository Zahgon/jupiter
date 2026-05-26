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
	"time"

	"github.com/apache/rocketmq-client-go/v2/consumer"
	"github.com/apache/rocketmq-client-go/v2/primitive"
	"github.com/douyu/jupiter/pkg/core/istats"
)

type FlowInfo struct {
	Name      string   `json:"name"`
	Addr      []string `json:"addr"`
	Topic     string   `json:"topic"`
	Group     string   `json:"group"`
	GroupType string   `json:"groupType"` // 类型， consumer 消费者， producer 生产者
	istats.FlowInfoBase
}

func consumeResultStr(result consumer.ConsumeResult) string { _ = "STUB: not implemented"; return "" }

func consumerMetricInterceptor() primitive.Interceptor {
	_ = "STUB: not implemented"
	return *new(primitive.Interceptor)
}

// 消息处理结果统计

// StoreTimestamp 消息存储到消息队列RocketMQ版服务端的时间戳

func consumerSlowInterceptor(topic string, rwTimeout time.Duration) primitive.Interceptor {
	_ = "STUB: not implemented"
	return *new(primitive.Interceptor)
}

func consumerSentinelInterceptor(add []string) primitive.Interceptor {
	_ = "STUB: not implemented"
	return *new(primitive.Interceptor)
}

func produceResultStr(result primitive.SendStatus) string { _ = "STUB: not implemented"; return "" }

func producerDefaultInterceptor(producer *Producer) primitive.Interceptor {
	_ = "STUB: not implemented"
	return *new(primitive.Interceptor)
}

// 消息处理结果统计

// 统一 metadata 传递.
func producerMDInterceptor(producer *Producer) primitive.Interceptor {
	_ = "STUB: not implemented"
	return *new(primitive.Interceptor)
}

func producerSentinelInterceptor(producer *Producer) primitive.Interceptor {
	_ = "STUB: not implemented"
	return *new(primitive.Interceptor)
}
