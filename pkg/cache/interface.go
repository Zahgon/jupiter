package cache

// Storage 接入本地缓存库需要实现的接口
type Storage[K comparable, V any] interface {
	GetCacheMapOrigin(key string, ids []K) (v map[K]V, idsNone []K)
	SetCacheMapOrigin(key string, idsNone []K, fn func([]K) (map[K]V, error), v map[K]V) (err error)
}

type Cache[K comparable, V any] struct {
	Storage[K, V]
}

// GetAndSetCacheData 获取缓存后数据
func (c *Cache[K, V]) GetAndSetCacheData(key string, id K, fn func() (V, error)) (value V, err error) {
	_ = "STUB: not implemented"
	return *new(V), nil
}

// GetCacheValue 获取缓存数据
func (c *Cache[K, V]) GetCacheValue(key string, id K) (value V) {
	_ = "STUB: not implemented"
	return *new(V)
}

// SetCacheValue 设置缓存数据
func (c *Cache[K, V]) SetCacheValue(key string, id K, fn func() (V, error)) (err error) {
	_ = "STUB: not implemented"
	return nil
}

// GetAndSetCacheMap 获取缓存后数据 map形式
func (c *Cache[K, V]) GetAndSetCacheMap(key string, ids []K, fn func([]K) (map[K]V, error)) (v map[K]V, err error) {
	_ = "STUB: not implemented"
	// 获取缓存数据
	return nil, nil
}

// 设置缓存数据

// GetCacheMap 获取缓存数据 map形式
func (c *Cache[K, V]) GetCacheMap(key string, ids []K) (v map[K]V) {
	_ = "STUB: not implemented"
	return nil
}

// SetCacheMap 设置缓存数据 map形式
func (c *Cache[K, V]) SetCacheMap(key string, ids []K, fn func([]K) (map[K]V, error)) (err error) {
	_ = "STUB: not implemented"
	return nil
}
