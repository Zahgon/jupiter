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

package xstring

// Addr2Hex converts address string to hex string, only support ipv4.
func Addr2Hex(str string) (string, error) { _ = "STUB: not implemented"; return "", nil }

// Hex2Addr converts hex string to address.
func Hex2Addr(str string) (string, error) { _ = "STUB: not implemented"; return "", nil }

// Strings ...
type Strings []string

// KickEmpty kick empty elements from ss
func KickEmpty(ss []string) Strings { _ = "STUB: not implemented"; return *new(Strings) }

func Kick(ss []string, remove func(item string) bool) Strings {
	_ = "STUB: not implemented"
	return *new(Strings)
}

// AnyBlank return true if ss has empty element
func AnyBlank(ss []string) bool { _ = "STUB: not implemented"; return false }
