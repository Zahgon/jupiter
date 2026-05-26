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

package ecode

import (
	"sync"

	"google.golang.org/grpc/codes"
)

// EcodeNum 低于10000均为系统错误码，业务错误码请使用10000以上
const EcodeNum int32 = 9999

var (
	aid              int
	maxCustomizeCode = 9999
	_codes           sync.Map
	// OK ...
	OK = add(int(codes.OK), "OK")
)

// Add ...
func Add(code int, message string) *spbStatus { _ = "STUB: not implemented"; return nil }

func add(code int, message string) *spbStatus { _ = "STUB: not implemented"; return nil }

// ExtractCodes cause from error to ecode.
func ExtractCodes(e error) *spbStatus { _ = "STUB: not implemented"; return nil }

// todo 不想做code类型转换，所以全部用grpc标准码处理
// 如果存在标准的grpc的错误，直接返回自定义的ecode编码
