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

package xdebug

import (
	"os"
	"sync"
)

var (
	isTestingMode     bool
	isDevelopmentMode = os.Getenv("JUPITER_MODE") == "dev"
)

// IsTestingMode 判断是否在测试模式下
var onceTest = sync.Once{}

// IsTestingMode ...
func IsTestingMode() bool { _ = "STUB: not implemented"; return false }

// IsDevelopmentMode 判断是否是生产模式
func IsDevelopmentMode() bool { _ = "STUB: not implemented"; return false }

// IfPanic ...
func IfPanic(err error) { _ = "STUB: not implemented"; return }

// PrettyJsonPrint ...
func PrettyJsonPrint(message string, obj interface{}) { _ = "STUB: not implemented"; return }

// PrettyJsonByte ...
func PrettyJsonByte(obj interface{}) string { _ = "STUB: not implemented"; return "" }

// PrettyKV ...
func PrettyKV(key string, val string) { _ = "STUB: not implemented"; return }

// PrettyKV ...
func PrettyKVWithPrefix(prefix string, key string, val string) { _ = "STUB: not implemented"; return }

// PrettyMap ...
func PrettyMap(data map[string]interface{}) { _ = "STUB: not implemented"; return }

// GetCurrentDirectory ...
func GetCurrentDirectory() string { _ = "STUB: not implemented"; return "" }

// 返回绝对路径  filepath.Dir(os.Args[0])去除最后一个元素的路径

// 将\替换成/
