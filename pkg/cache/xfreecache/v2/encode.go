package xfreecache

// 序列化，如果是pb格式，则使用proto序列化
func marshal[T any](cacheData T) (data []byte, err error) {
	_ = "STUB: not implemented"
	return nil, nil
}

// 反序列化，如果是pb格式，则使用proto序列化
func unmarshal[T any](body []byte) (value T, err error) {
	_ = "STUB: not implemented"
	return *new(T), nil
}

// Constrained to proto.Message
// Peek the type inside T (as T= *SomeProtoMsgType)

// Make a new one, and throw it back into T
