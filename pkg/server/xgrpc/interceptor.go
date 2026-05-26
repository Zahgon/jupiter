// Copyright 2020 Douyu
//
// Licensed under the Apache License, Version 2.0 (the "License");
// you may not use this file except in compliance with the License.
// You may obtain a copy of the License at
//
//     http://www.apache.org/licenses/LICENSE-2.0
//
// Unless required by applicable law or agreed to in writing, software
// distributed under the License is distributed on an "AS IS" BASIS,
// WITHOUT WARRANTIES OR CONDITIONS OF ANY KIND, either express or implied.
// See the License for the specific language governing permissions and
// limitations under the License.

package xgrpc

import (
	"context"
	"time"

	"github.com/douyu/jupiter/pkg/xlog"
	"google.golang.org/grpc"
)

func prometheusUnaryServerInterceptor(ctx context.Context, req interface{}, info *grpc.UnaryServerInfo, handler grpc.UnaryHandler) (interface{}, error) {
	_ = "STUB: not implemented"
	return nil, nil
}

func prometheusStreamServerInterceptor(srv interface{}, ss grpc.ServerStream, info *grpc.StreamServerInfo, handler grpc.StreamHandler) error {
	_ = "STUB: not implemented"
	return nil
}

func NewTraceUnaryServerInterceptor() grpc.UnaryServerInterceptor {
	_ = "STUB: not implemented"
	return *new(grpc.UnaryServerInterceptor)
}

type contextedServerStream struct {
	grpc.ServerStream
	ctx context.Context
}

// Context ...
func (css contextedServerStream) Context() context.Context {
	_ = "STUB: not implemented"
	return *new(context.Context)
}

func NewTraceStreamServerInterceptor() grpc.StreamServerInterceptor {
	_ = "STUB: not implemented"
	return *new(grpc.StreamServerInterceptor)
}

func extractAID(ctx context.Context) string { _ = "STUB: not implemented"; return "" }

// recoveryStreamServerInterceptor handles panic recovery for stream
func recoveryStreamServerInterceptor(logger *xlog.Logger) grpc.StreamServerInterceptor {
	_ = "STUB: not implemented"
	return *new(grpc.StreamServerInterceptor)
}

// recoveryUnaryServerInterceptor handles panic recovery for unary
func recoveryUnaryServerInterceptor(logger *xlog.Logger) grpc.UnaryServerInterceptor {
	_ = "STUB: not implemented"
	return *new(grpc.UnaryServerInterceptor)
}

// slowLogStreamServerInterceptor logs slow requests for stream
func slowLogStreamServerInterceptor(logger *xlog.Logger, slowThreshold time.Duration) grpc.StreamServerInterceptor {
	_ = "STUB: not implemented"
	return *new(grpc.StreamServerInterceptor)
}

// slowLogUnaryServerInterceptor logs slow requests for unary
func slowLogUnaryServerInterceptor(logger *xlog.Logger, slowThreshold time.Duration) grpc.UnaryServerInterceptor {
	_ = "STUB: not implemented"
	return *new(grpc.UnaryServerInterceptor)
}

func getClientIP(ctx context.Context) (string, error) { _ = "STUB: not implemented"; return "", nil }

func getPeer(ctx context.Context) map[string]string { _ = "STUB: not implemented"; return nil }

func NewSentinelUnaryServerInterceptor() grpc.UnaryServerInterceptor {
	_ = "STUB: not implemented"
	return *new(grpc.UnaryServerInterceptor)
}
