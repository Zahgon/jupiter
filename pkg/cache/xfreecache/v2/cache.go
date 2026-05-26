package xfreecache

func (l *localStorage[K, V]) GetCacheMapOrigin(key string, ids []K) (v map[K]V, idsNone []K) {
	_ = "STUB: not implemented"
	return nil, nil
}

// id去重

// 反序列化

func (l *localStorage[K, V]) SetCacheMapOrigin(key string, idsNone []K, fn func([]K) (map[K]V, error), v map[K]V) (err error) {
	_ = "STUB: not implemented"
	return nil
}

// 执行函数

// 先填入返回值，再判断错误返回

// 写入缓存

// 序列化

func (l *localStorage[K, V]) getKey(key string, id K) string { _ = "STUB: not implemented"; return "" }
