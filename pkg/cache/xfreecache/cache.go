package xfreecache

type storage interface {
	// SetCacheData 设置缓存数据 key：缓存key data：缓存数据
	SetCacheData(key string, data []byte) (err error)
	// GetCacheData 存储缓存数据 key：缓存key data：缓存数据
	GetCacheData(key string) (data []byte, err error)
}

type cache struct {
	storage
}

// GetAndSetCacheData 获取缓存后数据
func (c *cache) GetAndSetCacheData(key string, fn func() ([]byte, error)) (v []byte, err error) {
	_ = "STUB: not implemented"
	return nil, nil
}

// 执行程序

// 如果程序报错了就不进行缓存
