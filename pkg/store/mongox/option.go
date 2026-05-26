package mongox

import (
	"time"

	"go.mongodb.org/mongo-driver/mongo"
	"go.uber.org/zap"
)

// Config ...
type (
	Config struct {
		Name string
		// DSN地址
		DSN string `json:"dsn" toml:"dsn"`
		// 创建连接的超时时间
		SocketTimeout time.Duration `json:"socketTimeout" toml:"socketTimeout"`
		// 连接池大小(最大连接数)
		PoolLimit int `json:"poolLimit" toml:"poolLimit"`

		logger *zap.Logger
	}
)

// StdConfig 返回标准配置
func StdConfig(name string) *Config { _ = "STUB: not implemented"; return nil }

// RawConfig 裸配置
func RawConfig(key string) *Config { _ = "STUB: not implemented"; return nil }

// DefaultConfig 默认配置
func DefaultConfig() *Config { _ = "STUB: not implemented"; return nil }

func (config *Config) Build() *mongo.Client { _ = "STUB: not implemented"; return nil }

func (config *Config) Singleton() *mongo.Client { _ = "STUB: not implemented"; return nil }
