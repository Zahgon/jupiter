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
)

// Unmarshaller ...
type Unmarshaller = func([]byte, interface{}) error

var defaultConfiguration = New()

// OnChange 注册change回调函数
func OnChange(fn func(*Configuration)) { _ = "STUB: not implemented"; return }

func OnLoaded(fn func(*Configuration)) { _ = "STUB: not implemented"; return }

// LoadFromDataSource load configuration from data source
// if data source supports dynamic config, a monitor goroutinue
// would be
func LoadFromDataSource(ds DataSource, unmarshaller Unmarshaller) error {
	_ = "STUB: not implemented"
	return nil
}

// Load loads configuration from provided provider with default defaultConfiguration.
func LoadFromReader(r io.Reader, unmarshaller Unmarshaller) error {
	_ = "STUB: not implemented"
	return nil
}

// Apply ...
func Apply(conf map[string]interface{}) error { _ = "STUB: not implemented"; return nil }

// Reset resets all to default settings.
func Reset() { _ = "STUB: not implemented"; return }

// Traverse ...
func Traverse(sep string) map[string]interface{} { _ = "STUB: not implemented"; return nil }

// Debug ...
func Debug(sep string) { _ = "STUB: not implemented"; return }

// Get returns an interface. For a specific value use one of the Get____ methods.
func Get(key string) interface{} { _ = "STUB: not implemented"; return nil }

// Exists returns whether key exists
func Exists(key string) bool { _ = "STUB: not implemented"; return false }

// Set set config value for key
func Set(key string, val interface{}) { _ = "STUB: not implemented"; return }
