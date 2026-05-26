package xdefer

import (
	"sync"
)

func NewStack() *DeferStack { _ = "STUB: not implemented"; return nil }

type DeferStack struct {
	fns []func() error
	mu  sync.RWMutex
}

func (ds *DeferStack) Push(fns ...func() error) { _ = "STUB: not implemented"; return }

func (ds *DeferStack) Clean() { _ = "STUB: not implemented"; return }
