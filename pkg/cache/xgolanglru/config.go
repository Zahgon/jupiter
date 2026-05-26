package xgolanglru

import (
	"time"

	"github.com/douyu/jupiter/pkg/cache"
)

type Config struct {
	Expire        time.Duration `json:"expire" toml:"expire"`               // 失效时间 【必填】
	DisableMetric bool          `json:"disableMetric" toml:"disableMetric"` // metric上报 false 开启  ture 关闭【选填，默认开启】
	Size          int           `json:"size" toml:"size"`                   // 缓存大小【选填，默认200000】
	Name          string        `json:"-" toml:"-"`                         // 本地缓存名称，用于日志标识&metric上报【选填】
}

// DefaultConfig 返回默认配置
func DefaultConfig() *Config { _ = "STUB: not implemented"; return nil }

// StdConfig 返回标准配置
func StdConfig(name string) *Config { _ = "STUB: not implemented"; return nil }

// StdNew 构建本地缓存实例 The entry size need less than 1/1024 of cache size
func StdNew[K comparable, V any](name string) (localCache *cache.Cache[K, V]) {
	_ = "STUB: not implemented"
	return nil
}

// New 构建本地缓存实例 缓存容量默认256MB 最小512KB 最大8GB
func New[K comparable, V any](c *Config) (localCache *cache.Cache[K, V]) {
	_ = "STUB: not implemented"
	// 校验参数
	return nil
}

// 如果没有配置大小，默认200000
