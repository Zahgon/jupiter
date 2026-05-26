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

package xerror

import (
	"google.golang.org/grpc/codes"
	"google.golang.org/grpc/status"
)

const (
	UnknownCode = 2
)

// Err struct
type Err struct {
	Ecode int32       `json:"error"`
	Msg   string      `json:"msg"`
	Data  interface{} `json:"data"`
}

// Error implements the error interface.
func (e *Err) Error() string { _ = "STUB: not implemented"; return "" }

// New returns an error object for the code, message.
func New(code codes.Code, message string) *Err { _ = "STUB: not implemented"; return nil }

// GetEcode return the packaged Ecode
func (e *Err) GetEcode() int32 { _ = "STUB: not implemented"; return 0 }

// GetMsg return the Msg
func (e *Err) GetMsg() string { _ = "STUB: not implemented"; return "" }

// GetData return the Data
func (e *Err) GetData() interface{} { _ = "STUB: not implemented"; return nil }

// WithMsg allows the programmer to override Msg and ruturn the new Err
func (e *Err) WithMsg(msg string) *Err { _ = "STUB: not implemented"; return nil }

// WithData allows the programmer to override Data and ruturn the new Err
func (e *Err) WithData(data interface{}) *Err { _ = "STUB: not implemented"; return nil }

// Convert try to convert an error to *Error.
// It supports wrapped errors.
func Convert(err error) *Err { _ = "STUB: not implemented"; return nil }

// 将status.error转化为Err

// GRPCStatus returns the Status represented by se.
func (e *Err) GRPCStatus() *status.Status { _ = "STUB: not implemented"; return nil }
