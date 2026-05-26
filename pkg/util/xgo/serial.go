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

package xgo

// SerialWithError ...
func SerialWithError(fns ...func() error) func() error { _ = "STUB: not implemented"; return nil }

// 创建一个迭代器
func SerialUntilError(fns ...func() error) func() error { _ = "STUB: not implemented"; return nil }

// return errors.Wrap(err, xstring.FunctionName(fn))

// 策略注入
type WhenError int

var (

	// ReturnWhenError ...
	ReturnWhenError WhenError = 1

	// ContinueWhenError ...
	ContinueWhenError WhenError = 2

	// PanicWhenError ...
	PanicWhenError WhenError = 3

	// LastErrorWhenError ...
	LastErrorWhenError WhenError = 4
)

// SerialWhenError ...
func SerialWhenError(we WhenError) func(fn ...func() error) func() error {
	_ = "STUB: not implemented"
	return nil
}

// 直接退出

// 继续执行

// panic

// 返回最后一个错误
