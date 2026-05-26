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

package conf

import (
	"io"
	"sync"
	"time"

	"github.com/pkg/errors"
)

// Configuration provides configuration for application.
type Configuration struct {
	mu       sync.RWMutex
	override map[string]interface{}
	keyDelim string

	keyMap    *sync.Map
	onChanges []func(*Configuration)
	onLoadeds []func(*Configuration)

	watchers map[string][]func(*Configuration)
	// TODO: concurrency protect
	loaded bool
}

const (
	defaultKeyDelim = "."
)

// New constructs a new Configuration with provider.
func New() *Configuration { _ = "STUB: not implemented"; return nil }

// SetKeyDelim set keyDelim of a defaultConfiguration instance.
func (c *Configuration) SetKeyDelim(delim string) {
	_ = "STUB: not implemented"

	// Sub returns new Configuration instance representing a sub tree of this instance.
	return
}

func (c *Configuration) Sub(key string) *Configuration { _ = "STUB: not implemented"; return nil }

// WriteConfig ...
func (c *Configuration) WriteConfig() error {
	_ = "STUB: not implemented"
	// return c.provider.Write(c.override)
	return nil
}

// OnChange 注册change回调函数
func (c *Configuration) OnChange(fn func(*Configuration)) { _ = "STUB: not implemented"; return }

func (c *Configuration) OnLoaded(fn func(*Configuration)) { _ = "STUB: not implemented"; return }

// LoadEnvironments reads os environments with prefix such as APP_
// PREFIX_FIELD1_FIELD2 will be translated into prefix.field1.field2
func (c *Configuration) LoadEnvironments(prefix string) { _ = "STUB: not implemented"; return }

// LoadFromDataSource ...
func (c *Configuration) LoadFromDataSource(ds DataSource, unmarshaller Unmarshaller) error {
	_ = "STUB: not implemented"
	return nil
}

func (c *Configuration) reflush(content []byte, unmarshal Unmarshaller) error {
	_ = "STUB: not implemented"
	return nil
}

// Load ...
func (c *Configuration) Load(content []byte, unmarshal Unmarshaller) error {
	_ = "STUB: not implemented"
	return nil
}

// Load loads configuration from provided data source.
func (c *Configuration) LoadFromReader(reader io.Reader, unmarshaller Unmarshaller) error {
	_ = "STUB: not implemented"
	return nil
}

func (c *Configuration) apply(conf map[string]interface{}) error {
	_ = "STUB: not implemented"
	return nil
}

func (c *Configuration) notifyChanges(changes map[string]interface{}) {
	_ = "STUB: not implemented"
	return
}

// 前缀匹配即可
// todo 可能产生错误匹配

// Set ...
func (c *Configuration) Set(key string, val interface{}) error {
	_ = "STUB: not implemented"
	return nil
}

// c.keyMap.Store(key, val)

func deepSearch(m map[string]interface{}, path []string) map[string]interface{} {
	_ = "STUB: not implemented"
	return nil
}

// Get returns the value associated with the key
func (c *Configuration) Get(key string) interface{} {
	_ = "STUB: not implemented"

	// GetString returns the value associated with the key as a string with default defaultConfiguration.
	return nil
}

func GetString(key string) string { _ = "STUB: not implemented"; return "" }

// GetString returns the value associated with the key as a string.
func (c *Configuration) GetString(key string) string { _ = "STUB: not implemented"; return "" }

// GetBool returns the value associated with the key as a boolean with default defaultConfiguration.
func GetBool(key string) bool { _ = "STUB: not implemented"; return false }

// GetBool returns the value associated with the key as a boolean.
func (c *Configuration) GetBool(key string) bool { _ = "STUB: not implemented"; return false }

// GetInt returns the value associated with the key as an integer with default defaultConfiguration.
func GetInt(key string) int { _ = "STUB: not implemented"; return 0 }

// GetInt returns the value associated with the key as an integer.
func (c *Configuration) GetInt(key string) int { _ = "STUB: not implemented"; return 0 }

// GetInt64 returns the value associated with the key as an integer with default defaultConfiguration.
func GetInt64(key string) int64 { _ = "STUB: not implemented"; return 0 }

// GetInt64 returns the value associated with the key as an integer.
func (c *Configuration) GetInt64(key string) int64 { _ = "STUB: not implemented"; return 0 }

// GetInt64Slice returns the value associated with the key as an integer slice with default defaultConfiguration.
func GetInt64Slice(key string) []int64 { _ = "STUB: not implemented"; return nil }

// GetInt64Slice returns the value associated with the key as an integer slice.
func (c *Configuration) GetInt64Slice(key string) []int64 { _ = "STUB: not implemented"; return nil }

// GetFloat64 returns the value associated with the key as a float64 with default defaultConfiguration.
func GetFloat64(key string) float64 { _ = "STUB: not implemented"; return 0 }

// GetFloat64 returns the value associated with the key as a float64.
func (c *Configuration) GetFloat64(key string) float64 { _ = "STUB: not implemented"; return 0 }

// GetTime returns the value associated with the key as time with default defaultConfiguration.
func GetTime(key string) time.Time { _ = "STUB: not implemented"; return *new(time.Time) }

// GetTime returns the value associated with the key as time.
func (c *Configuration) GetTime(key string) time.Time {
	_ = "STUB: not implemented"
	return *new(time.Time)
}

// GetDuration returns the value associated with the key as a duration with default defaultConfiguration.
func GetDuration(key string) time.Duration { _ = "STUB: not implemented"; return *new(time.Duration) }

// GetDuration returns the value associated with the key as a duration.
func (c *Configuration) GetDuration(key string) time.Duration {
	_ = "STUB: not implemented"
	return *new(time.Duration)
}

// GetStringSlice returns the value associated with the key as a slice of strings with default defaultConfiguration.
func GetStringSlice(key string) []string { _ = "STUB: not implemented"; return nil }

// GetStringSlice returns the value associated with the key as a slice of strings.
func (c *Configuration) GetStringSlice(key string) []string { _ = "STUB: not implemented"; return nil }

// GetSlice returns the value associated with the key as a slice of strings with default defaultConfiguration.
func GetSlice(key string) []interface{} { _ = "STUB: not implemented"; return nil }

// GetSlice returns the value associated with the key as a slice of strings.
func (c *Configuration) GetSlice(key string) []interface{} { _ = "STUB: not implemented"; return nil }

// GetStringMap returns the value associated with the key as a map of interfaces with default defaultConfiguration.
func GetStringMap(key string) map[string]interface{} { _ = "STUB: not implemented"; return nil }

// GetStringMap returns the value associated with the key as a map of interfaces.
func (c *Configuration) GetStringMap(key string) map[string]interface{} {
	_ = "STUB: not implemented"
	return nil
}

// GetStringMapString returns the value associated with the key as a map of strings with default defaultConfiguration.
func GetStringMapString(key string) map[string]string { _ = "STUB: not implemented"; return nil }

// GetStringMapString returns the value associated with the key as a map of strings.
func (c *Configuration) GetStringMapString(key string) map[string]string {
	_ = "STUB: not implemented"
	return nil
}

// GetStringMapStringSlice returns the value associated with the key as a map to a slice of strings with default defaultConfiguration.
func GetStringMapStringSlice(key string) map[string][]string { _ = "STUB: not implemented"; return nil }

// GetStringMapStringSlice returns the value associated with the key as a map to a slice of strings.
func (c *Configuration) GetStringMapStringSlice(key string) map[string][]string {
	_ = "STUB: not implemented"
	return nil
}

// UnmarshalWithExpect unmarshal key, returns expect if failed
func UnmarshalWithExpect(key string, expect interface{}) interface{} {
	_ = "STUB: not implemented"
	return nil
}

// UnmarshalWithExpect unmarshal key, returns expect if failed
func (c *Configuration) UnmarshalWithExpect(key string, expect interface{}) interface{} {
	_ = "STUB: not implemented"
	return nil
}

// UnmarshalKey takes a single key and unmarshal it into a Struct with default defaultConfiguration.
func UnmarshalKey(key string, rawVal interface{}, opts ...GetOption) error {
	_ = "STUB: not implemented"
	return nil
}

// ErrInvalidKey ...
var ErrInvalidKey = errors.New("invalid key, maybe not exist in config")

// UnmarshalKey takes a single key and unmarshal it into a Struct.
func (c *Configuration) UnmarshalKey(key string, rawVal interface{}, opts ...GetOption) error {
	_ = "STUB: not implemented"
	return nil
}

func (c *Configuration) find(key string) interface{} { _ = "STUB: not implemented"; return nil }

func lookup(prefix string, target map[string]interface{}, data map[string]interface{}, sep string) {
	_ = "STUB: not implemented"
	return
}

func (c *Configuration) traverse(sep string) map[string]interface{} {
	_ = "STUB: not implemented"
	return nil
}
