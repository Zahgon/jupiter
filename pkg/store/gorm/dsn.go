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

package gorm

import (
	"errors"
)

// DSN ...
type DSN struct {
	User     string            // Username
	Password string            // Password (requires User)
	Net      string            // Network type
	Addr     string            // Network address (requires Net)
	DBName   string            // Database name
	Params   map[string]string // Connection parameters
}

var (
	errInvalidDSNUnescaped = errors.New("invalid DSN: did you forget to escape a param value")
	errInvalidDSNAddr      = errors.New("invalid DSN: network address not terminated (missing closing brace)")
	errInvalidDSNNoSlash   = errors.New("invalid DSN: missing the slash separating the database name")
)

// parseDSN parses the DSN string to a NodeConfig.
func parseDSN(dsn string) (cfg *DSN, err error) {
	_ = "STUB: not implemented"
	// New config with some default values
	return nil, nil
}

// [user[:password]@][net[(addr)]]/dbname[?param1=value1&paramN=valueN]
// Find the last '/' (since the password or the net addr might contain a '/')

// left part is empty if i <= 0

// [username[:password]@][protocol[(address)]]
// Find the last '@' in dsn[:i]

// username[:password]
// Find the first ':' in dsn[:j]

// [protocol[(address)]]
// Find the first '(' in dsn[j+1:i]

// dsn[i-1] must be == ')' if an address is specified

// dbname[?param1=value1&...&paramN=valueN]
// Find the first '?' in dsn[i+1:]

func parseDSNParams(cfg *DSN, params string) (err error) { _ = "STUB: not implemented"; return nil }

// lazy init
