package xfieldmask

import (
	"google.golang.org/protobuf/proto"
)

// NestedFieldMask helps to build a nested field mask.
type NestedFieldMask map[string]NestedFieldMask

type MaskMode uint32

const (
	// FiledMaskMode_Filter indicates that the only fields in fieldmask should be kept.
	MaskMode_Filter MaskMode = 0
	// FiledMaskMode_Prune indicates that the field in fieldmask should be removed.
	MaskMode_Prune MaskMode = 1
)

// New returns a new NestedFieldMask with the given field mask.
func New(path []string) NestedFieldMask { _ = "STUB: not implemented"; return *new(NestedFieldMask) }

// NewWithPaths returns a new NestedFieldMask with the given paths.
func NewWithPaths(paths ...string) NestedFieldMask {
	_ = "STUB: not implemented"
	return *new(NestedFieldMask)
}

func (mask NestedFieldMask) Filter(m proto.Message) { _ = "STUB: not implemented"; return }

// repeated field type

func (mask NestedFieldMask) Prune(m proto.Message) { _ = "STUB: not implemented"; return }

// repeated field type

func (mask NestedFieldMask) Masked(path string) bool { _ = "STUB: not implemented"; return false }
