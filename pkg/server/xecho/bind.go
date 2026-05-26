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

package xecho

import (
	"reflect"

	"github.com/labstack/echo/v4"
)

type (
	// ProtoBinder is the default implementation of the Binder interface.
	ProtoBinder struct{}

	// BindUnmarshaler is the interface used to wrap the UnmarshalParam method.
	// Types that don't implement this, but do implement encoding.TextUnmarshaler
	// will use that interface instead.
	BindUnmarshaler = echo.BindUnmarshaler
)

// BindPathParams binds path params to bindable object
func (b *ProtoBinder) BindPathParams(c echo.Context, i interface{}) error {
	_ = "STUB: not implemented"
	return nil
}

// BindQueryParams binds query params to bindable object
func (b *ProtoBinder) BindQueryParams(c echo.Context, i interface{}) error {
	_ = "STUB: not implemented"
	return nil
}

// BindBody binds request body contents to bindable object
// NB: then binding forms take note that this implementation uses standard library form parsing
// which parses form data from BOTH URL and BODY if content type is not echo.MIMEMultipartForm
// See non-echo.MIMEMultipartForm: https://golang.org/pkg/net/http/#Request.ParseForm
// See echo.MIMEMultipartForm: https://golang.org/pkg/net/http/#Request.ParseMultipartForm
func (b *ProtoBinder) BindBody(c echo.Context, i interface{}) (err error) {
	_ = "STUB: not implemented"
	return nil
}

// BindHeaders binds HTTP headers to a bindable object
func (b *ProtoBinder) BindHeaders(c echo.Context, i interface{}) error {
	_ = "STUB: not implemented"
	return nil
}

// Bind implements the `Binder#Bind` function.
// Binding is done in following order: 1) path params; 2) query params; 3) request body. Each step COULD override previous
// step binded values. For single source binding use their own methods BindBody, BindQueryParams, BindPathParams.
func (b *ProtoBinder) Bind(i interface{}, c echo.Context) (err error) {
	_ = "STUB: not implemented"
	return nil
}

// Only bind query parameters for GET/DELETE/HEAD to avoid unexpected behavior with destination struct binding from body.
// For example a request URL `&id=1&lang=en` with body `{"id":100,"lang":"de"}` would lead to precedence issues.
// The HTTP method check restores pre-v4.1.11 behavior to avoid these problems (see issue #1670)

// bindData will bind data ONLY fields in destination struct that have EXPLICIT tag
func (b *ProtoBinder) bindData(destination interface{}, data map[string][]string, tag string) error {
	_ = "STUB: not implemented"
	return nil
}

// Map

// !struct

// incompatible type, data is probably to be found in the body

// if anonymous struct with query/param/form tags, report an error

// If tag is nil, we inspect if the field is a not BindUnmarshaler struct and try to bind data into it (might contains fields with tags).
// structs that implement BindUnmarshaler are binded only when they have explicit tag

// does not have explicit tag and is not an ordinary struct - so move to next field

// Go json.Unmarshal supports case insensitive binding.  However the
// url params are bound case sensitive which is inconsistent.  To
// fix this we must check all of the map values in a
// case-insensitive search.

// Call this first, in case we're dealing with an alias to an array type

func setWithProperType(valueKind reflect.Kind, val string, structField reflect.Value) error {
	_ = "STUB: not implemented"
	// But also call it here, in case we're dealing with an array of BindUnmarshalers
	return nil
}

func unmarshalField(valueKind reflect.Kind, val string, field reflect.Value) (bool, error) {
	_ = "STUB: not implemented"
	return false, nil
}

func unmarshalFieldNonPtr(value string, field reflect.Value) (bool, error) {
	_ = "STUB: not implemented"
	return false, nil
}

func unmarshalFieldPtr(value string, field reflect.Value) (bool, error) {
	_ = "STUB: not implemented"

	// Initialize the pointer to a nil value
	return false, nil
}

func setIntField(value string, bitSize int, field reflect.Value) error {
	_ = "STUB: not implemented"
	return nil
}

func setUintField(value string, bitSize int, field reflect.Value) error {
	_ = "STUB: not implemented"
	return nil
}

func setBoolField(value string, field reflect.Value) error { _ = "STUB: not implemented"; return nil }

func setFloatField(value string, bitSize int, field reflect.Value) error {
	_ = "STUB: not implemented"
	return nil
}
