package redis

import (
	"context"

	"github.com/go-redis/redis/v8"

	"github.com/douyu/jupiter/pkg/xlog"
)

type redigoContextKeyType struct{}

var ctxBegKey = redigoContextKeyType{}

type interceptor struct {
	beforeProcess         func(ctx context.Context, cmd redis.Cmder) (context.Context, error)
	afterProcess          func(ctx context.Context, cmd redis.Cmder) error
	beforeProcessPipeline func(ctx context.Context, cmds []redis.Cmder) (context.Context, error)
	afterProcessPipeline  func(ctx context.Context, cmds []redis.Cmder) error
}

func (i *interceptor) BeforeProcess(ctx context.Context, cmd redis.Cmder) (context.Context, error) {
	_ = "STUB: not implemented"
	return *new(context.Context), nil
}

func (i *interceptor) AfterProcess(ctx context.Context, cmd redis.Cmder) error {
	_ = "STUB: not implemented"
	return nil
}

func (i *interceptor) BeforeProcessPipeline(ctx context.Context, cmds []redis.Cmder) (context.Context, error) {
	_ = "STUB: not implemented"
	return *new(context.Context), nil
}

func (i *interceptor) AfterProcessPipeline(ctx context.Context, cmds []redis.Cmder) error {
	_ = "STUB: not implemented"
	return nil
}

func newInterceptor(compName string, config *Config, logger *xlog.Logger) *interceptor {
	_ = "STUB: not implemented"
	return nil
}

func (i *interceptor) setBeforeProcess(p func(ctx context.Context, cmd redis.Cmder) (context.Context, error)) *interceptor {
	_ = "STUB: not implemented"
	return nil
}

func (i *interceptor) setAfterProcess(p func(ctx context.Context, cmd redis.Cmder) error) *interceptor {
	_ = "STUB: not implemented"
	return nil
}

func (i *interceptor) setBeforeProcessPipeline(p func(ctx context.Context, cmds []redis.Cmder) (context.Context, error)) *interceptor {
	_ = "STUB: not implemented"
	return nil
}

func (i *interceptor) setAfterProcessPipeline(p func(ctx context.Context, cmds []redis.Cmder) error) *interceptor {
	_ = "STUB: not implemented"
	return nil
}

func fixedInterceptor(compName string, addr string, config *Config, logger *xlog.Logger) *interceptor {
	_ = "STUB: not implemented"
	return nil
}

func debugInterceptor(compName string, addr string, config *Config, logger *xlog.Logger) *interceptor {
	_ = "STUB: not implemented"
	return nil
}

// nolint

// nolint

// nolint

// nolint

// nolint

// nolint

// nolint

func metricInterceptor(compName string, addr string, config *Config, logger *xlog.Logger) *interceptor {
	_ = "STUB: not implemented"
	return nil
}

func accessInterceptor(compName string, addr string, config *Config, logger *xlog.Logger) *interceptor {
	_ = "STUB: not implemented"
	return nil
}

// error

// error

func traceInterceptor(compName string, addr string, config *Config, logger *xlog.Logger) *interceptor {
	_ = "STUB: not implemented"
	return nil
}

func response(cmd redis.Cmder) string { _ = "STUB: not implemented"; return "" }

func getCmdsName(cmds []redis.Cmder) string { _ = "STUB: not implemented"; return "" }

func sentinelInterceptor(compName string, addr string, config *Config, logger *xlog.Logger) *interceptor {
	_ = "STUB: not implemented"
	return nil
}

// skip redis.Nil error
