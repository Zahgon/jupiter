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

package grpc

import (
	"google.golang.org/grpc"
)

type ClientConn = grpc.ClientConn

func newGRPCClient(config *Config) (*grpc.ClientConn, error) {
	_ = "STUB: not implemented"
	return nil, nil
}

// 默认使用block连接，失败后fallback到异步连接

func getDialOptions(config *Config) []grpc.DialOption { _ = "STUB: not implemented"; return nil }
