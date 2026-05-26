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

package xgoframe

import (
	"context"

	"github.com/douyu/jupiter/pkg/server"
	"github.com/gogf/gf/net/ghttp"
)

// Server is server core struct
type Server struct {
	*ghttp.Server
	config *Config
}

func newServer(config *Config) *Server { _ = "STUB: not implemented"; return nil }

// Serve ..
func (s *Server) Serve() error { _ = "STUB: not implemented"; return nil }

// Stop ..
func (s *Server) Stop() error { _ = "STUB: not implemented"; return nil }

// GracefulStop ..
func (s *Server) GracefulStop(ctx context.Context) error {
	_ = "STUB: not implemented"

	// Info ..
	return nil
}

func (s *Server) Info() *server.ServiceInfo { _ = "STUB: not implemented"; return nil }

// Healthz
func (s *Server) Healthz() bool { _ = "STUB: not implemented"; return false }
