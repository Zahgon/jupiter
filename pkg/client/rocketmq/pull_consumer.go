package rocketmq

import (
	"context"
	"sync/atomic"

	"github.com/apache/rocketmq-client-go/v2"
	"github.com/apache/rocketmq-client-go/v2/primitive"
)

type PullConsumer struct {
	rocketmq.PullConsumer
	name string
	PullConsumerConfig

	subscribers  map[string]func()
	interceptors []primitive.Interceptor
	started      *atomic.Bool
	done         chan struct{}
}

func (conf *PullConsumerConfig) Build() *PullConsumer { _ = "STUB: not implemented"; return nil }

// 服务启动前先start

func (cc *PullConsumer) Start() error { _ = "STUB: not implemented"; return nil }

// 增加广播模式

// 初始化 PushConsumer

// 在应用退出的时候，保证注销

// MustStart panics when error found.
func (cc *PullConsumer) MustStart() { _ = "STUB: not implemented"; return }

func (cc *PullConsumer) Poll(ctx context.Context, f func(context.Context, []*primitive.MessageExt) error) {
	_ = "STUB: not implemented"
	return
}

func (cc *PullConsumer) Close() { _ = "STUB: not implemented"; return }
