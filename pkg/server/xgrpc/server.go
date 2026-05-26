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
	"net"

	"github.com/douyu/jupiter/pkg/server"
	"google.golang.org/grpc"
)

// Server ...
type Server struct {
	*grpc.Server
	listener net.Listener
	*Config
}

func newServer(config *Config) (*Server, error) { _ = "STUB: not implemented"; return nil, nil }

func (s *Server) Healthz() bool {
	_ = "STUB: not implemented"

	// Server implements server.Server interface.
	return false
}

func (s *Server) Serve() error {
	_ = "STUB: not implemented"
	// display grpc server method list
	return nil
}

// display grpc server addr

// Stop implements server.Server interface
// it will terminate echo server immediately
func (s *Server) Stop() error { _ = "STUB: not implemented"; return nil }

// GracefulStop implements server.Server interface
// it will stop echo server gracefully
func (s *Server) GracefulStop(ctx context.Context) error { _ = "STUB: not implemented"; return nil }

// Info returns server info, used by governor and consumer balancer
func (s *Server) Info() *server.ServiceInfo { _ = "STUB: not implemented"; return nil }
