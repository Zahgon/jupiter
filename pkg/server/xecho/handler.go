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

package xecho

import (
	"github.com/labstack/echo/v4"
	"google.golang.org/protobuf/encoding/protojson"
)

// pbjson is a protojson.MarshalOptions with some default options.
var pbjson = protojson.MarshalOptions{
	Multiline:       false,
	UseEnumNumbers:  true,
	EmitUnpopulated: true,
}

// ProtoError ...
func ProtoError(c echo.Context, code int, e error) error { _ = "STUB: not implemented"; return nil }

// ProtoJSON sends a Protobuf JSON response with status code and data.
func ProtoJSON(c echo.Context, code int, i interface{}) error {
	_ = "STUB: not implemented"
	return nil
}

// protobuf output

// json output

var grpcBinder = &ProtoBinder{}

// GRPCProxyWrapper ...
func GRPCProxyWrapper(h interface{}) echo.HandlerFunc {
	_ = "STUB: not implemented"
	return *new(echo.HandlerFunc)
}
