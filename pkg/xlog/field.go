// Copyright 2022 Douyu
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

package xlog

import (
	"time"
)

// 应用唯一标识符
func FieldAid(value string) Field { _ = "STUB: not implemented"; return *new(Field) }

// 模块
func FieldMod(value string) Field { _ = "STUB: not implemented"; return *new(Field) }

// 依赖的实例名称。以mysql为例，"dsn = "root:juno@tcp(127.0.0.1:3306)/juno?charset=utf8"，addr为 "127.0.0.1:3306"
func FieldAddr(value string) Field { _ = "STUB: not implemented"; return *new(Field) }

// FieldAddrAny ...
func FieldAddrAny(value interface{}) Field {
	_ = "STUB: not implemented"
	return *

	// FieldName ...
	new(Field)
}

func FieldName(value string) Field { _ = "STUB: not implemented"; return *new(Field) }

// FieldType ...
func FieldType(value string) Field { _ = "STUB: not implemented"; return *new(Field) }

// FieldCode ...
func FieldCode(value int32) Field { _ = "STUB: not implemented"; return *new(Field) }

// 耗时时间
func FieldCost(value time.Duration) Field { _ = "STUB: not implemented"; return *new(Field) }

// FieldKey ...
func FieldKey(value string) Field { _ = "STUB: not implemented"; return *new(Field) }

// 耗时时间
func FieldKeyAny(value interface{}) Field {
	_ = "STUB: not implemented"
	return *

	// FieldValue ...
	new(Field)
}

func FieldValue(value string) Field { _ = "STUB: not implemented"; return *new(Field) }

// FieldValueAny ...
func FieldValueAny(value interface{}) Field { _ = "STUB: not implemented"; return *new(Field) }

// FieldErrKind ...
func FieldErrKind(value string) Field { _ = "STUB: not implemented"; return *new(Field) }

// FieldErr ...
func FieldErr(err error) Field {
	_ = "STUB: not implemented"
	return *

	// FieldErr ...
	new(Field)
}

func FieldStringErr(err string) Field {
	_ = "STUB: not implemented"
	return *

	// FieldExtMessage ...
	new(Field)
}

func FieldExtMessage(vals ...interface{}) Field { _ = "STUB: not implemented"; return *new(Field) }

// FieldStack ...
func FieldStack(value []byte) Field { _ = "STUB: not implemented"; return *new(Field) }

// FieldMethod ...
func FieldMethod(value string) Field { _ = "STUB: not implemented"; return *new(Field) }

// FieldEvent ...
func FieldEvent(value string) Field { _ = "STUB: not implemented"; return *new(Field) }

// FieldHost ...
func FieldHost(value string) Field { _ = "STUB: not implemented"; return *new(Field) }

// FieldReqAID ...
func FieldReqAID(value string) Field { _ = "STUB: not implemented"; return *new(Field) }

// FieldIP ...
func FieldIP(value string) Field { _ = "STUB: not implemented"; return *new(Field) }

// FieldReqHost ...
func FieldReqHost(value string) Field { _ = "STUB: not implemented"; return *new(Field) }

// FieldColor ...
func FieldColor(value string) Field { _ = "STUB: not implemented"; return *new(Field) }

// FieldStdMethod ...
func FieldStdMethod(value string) Field { _ = "STUB: not implemented"; return *new(Field) }

// FieldTID ...
func FieldTID(value string) Field { _ = "STUB: not implemented"; return *new(Field) }
