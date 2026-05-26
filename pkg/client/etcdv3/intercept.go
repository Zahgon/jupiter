package etcdv3

import (
	"google.golang.org/grpc"
)

func traceUnaryClientInterceptor() grpc.UnaryClientInterceptor {
	_ = "STUB: not implemented"
	return *new(grpc.UnaryClientInterceptor)
}

func traceStreamClientInterceptor() grpc.StreamClientInterceptor {
	_ = "STUB: not implemented"
	return *new(grpc.StreamClientInterceptor)
}
