package xfreecache

type localStorage[K comparable, V any] struct {
	config *Config
}

func (l *localStorage[K, V]) setCacheData(key string, data []byte) (err error) {
	_ = "STUB: not implemented"
	return nil
}

// metric report

func (l *localStorage[K, V]) getCacheData(key string) (data []byte, err error) {
	_ = "STUB: not implemented"
	return nil, nil
}

// metric report
