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

package xgoframe

import (
	rstatus "google.golang.org/genproto/googleapis/rpc/status"
	"google.golang.org/grpc/status"
	"google.golang.org/protobuf/proto"
)

// EmptyMessage ...
type EmptyMessage struct{}

// Reset ...
func (m *EmptyMessage) Reset() {
	_ = "STUB: not implemented"

	// String ...
	return
}

func (m *EmptyMessage) String() string {
	_ = "STUB: not implemented"

	// ProtoMessage ...
	return ""
}

func (*EmptyMessage) ProtoMessage() {
	_ = "STUB: not implemented"

	// GRPCProxyMessage ...
	return
}

type GRPCProxyMessage struct {
	Error   int           `protobuf:"varint,1,opt,name=error" json:"error"`
	Message string        `protobuf:"bytes,2,opt,name=msg" json:"msg"`
	Data    proto.Message `protobuf:"bytes,3,opt,name=data" json:"data"`
}

// Reset ...
func (m *GRPCProxyMessage) Reset() { _ = "STUB: not implemented"; return }

// String ...
func (m *GRPCProxyMessage) String() string { _ = "STUB: not implemented"; return "" }

// ProtoMessage ...
func (*GRPCProxyMessage) ProtoMessage() {
	_ = "STUB: not implemented"

	// MarshalJSONPB ...
	return
}

func (m *GRPCProxyMessage) MarshalJSONPB() ([]byte, error) {
	_ = "STUB: not implemented"
	return nil, nil
}

type statusErr struct {
	s *rstatus.Status
}

// Proto ...
func (e *statusErr) Proto() *rstatus.Status { _ = "STUB: not implemented"; return nil }

func init() {
	s, _ := status.FromError(errMicroDefault)
	de, _ := statusFromString(s.Message())
	_ = de.Proto()
}
func statusFromString(s string) (*statusErr, bool) { _ = "STUB: not implemented"; return nil, false }

func createStatusErr(code uint32, msg string) string { _ = "STUB: not implemented"; return "" }
