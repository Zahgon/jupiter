package governor

import (
	"github.com/douyu/jupiter/pkg/xlog"
)

// ModName ..
const ModName = "govern"

// Config ...
type Config struct {
	Host    string
	Port    int
	Network string `json:"network" toml:"network"`
	logger  *xlog.Logger
	Enable  bool

	// ServiceAddress service address in registry info, default to 'Host:Port'
	ServiceAddress string
}

// StdConfig represents Standard gRPC Server config
// which will parse config by conf package,
// panic if no config key found in conf
func StdConfig(name string) *Config { _ = "STUB: not implemented"; return nil }

// RawConfig ...
func RawConfig(key string) *Config { _ = "STUB: not implemented"; return nil }

// DefaultConfig represents default config
// User should construct config base on DefaultConfig
func DefaultConfig() *Config { _ = "STUB: not implemented"; return nil }

// Build ...
func (config *Config) Build() *Server { _ = "STUB: not implemented"; return nil }

// Address ...
func (config Config) Address() string { _ = "STUB: not implemented"; return "" }
