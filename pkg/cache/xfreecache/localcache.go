package xfreecache

import (
	"github.com/coocood/freecache"
)

type LocalCache struct {
	cache
}

type localStorage struct {
	cache *freecache.Cache
	req   Config
}

func (l *localStorage) SetCacheData(key string, data []byte) (err error) {
	_ = "STUB: not implemented"
	return nil
}

// metric report

func (l *localStorage) GetCacheData(key string) (data []byte, err error) {
	_ = "STUB: not implemented"
	return nil, nil
}

// metric report
