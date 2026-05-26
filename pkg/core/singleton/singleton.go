package singleton

import (
	"sync"

	"github.com/douyu/jupiter/pkg/core/constant"
)

var singleton sync.Map

func genkey(module constant.Module, key string) string { _ = "STUB: not implemented"; return "" }

func Load(module constant.Module, key string) (interface{}, bool) {
	_ = "STUB: not implemented"
	return nil, false
}

func Store(module constant.Module, key string, val interface{}) { _ = "STUB: not implemented"; return }
