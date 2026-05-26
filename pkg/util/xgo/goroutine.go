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

import (
	"time"
)

// Serial 串行
func Serial(fns ...func()) func() { _ = "STUB: not implemented"; return nil }

// Parallel 并发执行
func Parallel(fns ...func()) func() { _ = "STUB: not implemented"; return nil }

//nolint: errcheck

// RestrictParallel 并发,最大并发量restrict
func RestrictParallel(restrict int, fns ...func()) func() { _ = "STUB: not implemented"; return nil }

// GoDirect ...
func GoDirect(fn interface{}, args ...interface{}) { _ = "STUB: not implemented"; return }

// 忽略返回值, goroutine执行的返回值通常都会忽略掉

// Go goroutine
func Go(fn func()) {
	_ = "STUB: not implemented"
	// nolint: errcheck
	return
}

// DelayGo goroutine
func DelayGo(delay time.Duration, fn func()) { _ = "STUB: not implemented"; return }

// SafeGo safe go
func SafeGo(fn func(), rec func(error)) { _ = "STUB: not implemented"; return }
