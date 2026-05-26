package xfreecache

import (
	"time"
)

type Config struct {
	Size          Size          // 缓存容量,最小512*1024 【必填】
	Expire        time.Duration // 失效时间 【必填】
	DisableMetric bool          // metric上报 false 开启  ture 关闭【选填，默认开启】
	Name          string        // 本地缓存名称，用于日志标识&metric上报【选填】
}

// DefaultConfig 返回默认配置
func DefaultConfig() Config { _ = "STUB: not implemented"; return *new(Config) }

// Build 构建本地缓存实例 The entry size need less than 1/1024 of cache size
func (c Config) Build() (localCache *LocalCache) { _ = "STUB: not implemented"; return nil }
