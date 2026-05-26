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
	spb "google.golang.org/genproto/googleapis/rpc/status"
	"google.golang.org/protobuf/proto"
	"google.golang.org/protobuf/types/known/anypb"
)

// Status ...
type Status interface {
}

type spbStatus struct {
	*spb.Status
}

// GetCodeAsInt ...
func (s *spbStatus) GetCodeAsInt() int {
	_ = "STUB: not implemented"

	// GetCodeAsUint32 ...
	return 0
}

func (s *spbStatus) GetCodeAsUint32() uint32 { _ = "STUB: not implemented"; return 0 }

// GetCodeAsBool ...
func (s *spbStatus) GetCodeAsBool() bool { _ = "STUB: not implemented"; return false }

// GetMessage ...
func (s *spbStatus) GetMessage(exts ...interface{}) string { _ = "STUB: not implemented"; return "" }

// GetDetailMessage ...
func (s *spbStatus) GetDetailMessage(exts ...interface{}) string {
	_ = "STUB: not implemented"
	return ""
}

// String ...
func (s *spbStatus) String() string { _ = "STUB: not implemented"; return "" }

// CauseCode ...
func (s *spbStatus) CauseCode() int { _ = "STUB: not implemented"; return 0 }

// Proto ...
func (s *spbStatus) Proto() *spb.Status { _ = "STUB: not implemented"; return nil }

// MustWithDetails ...
func (s *spbStatus) MustWithDetails(details ...interface{}) *spbStatus {
	_ = "STUB: not implemented"
	return nil
}

// WithDetails returns a new status with the provided details messages appended to the status.
// If any errors are encountered, it returns nil and the first error encountered.
func (s *spbStatus) WithDetails(details ...interface{}) (*spbStatus, error) {
	_ = "STUB: not implemented"
	return nil, nil
}

func marshalAny(obj interface{}) (*anypb.Any, error) { _ = "STUB: not implemented"; return nil, nil }

func marshalAnyProtoMessage(pb proto.Message) (*anypb.Any, error) {
	_ = "STUB: not implemented"
	return nil, nil
}
