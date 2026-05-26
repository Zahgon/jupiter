package redis

import (
	"github.com/go-redis/redis/v8"
)

type Client struct {
	master *redis.Client
	slave  []*redis.Client
	config *Config
}

func (ins *Client) CmdOnMaster() *redis.Client { _ = "STUB: not implemented"; return nil }

func (ins *Client) CmdOnSlave() *redis.Client { _ = "STUB: not implemented"; return nil }

// Singleton returns a singleton client conn.
func (config *Config) Singleton() (*Client, error) { _ = "STUB: not implemented"; return nil, nil }

// MustSingleton panics when error found.
func (config *Config) MustSingleton() *Client { _ = "STUB: not implemented"; return nil }

// MustBuild panics when error found.
func (config *Config) MustBuild() *Client { _ = "STUB: not implemented"; return nil }

// Build ..
func (config *Config) Build() (*Client, error) { _ = "STUB: not implemented"; return nil, nil }

func (config *Config) build(addr, user, pass string) (*redis.Client, error) {
	_ = "STUB: not implemented"
	return nil, nil
}
