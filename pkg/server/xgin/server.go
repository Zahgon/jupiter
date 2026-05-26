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

package xgin

import (
	"context"
	"net"
	"net/http"

	"github.com/douyu/jupiter/pkg/server"
	"github.com/gin-gonic/gin"
)

// Server ...
type Server struct {
	*gin.Engine
	Server   *http.Server
	config   *Config
	listener net.Listener
}

func newServer(config *Config) *Server { _ = "STUB: not implemented"; return nil }

// Upgrade protocol to WebSocket
func (s *Server) Upgrade(ws *WebSocket) gin.IRoutes {
	_ = "STUB: not implemented"
	return *new(gin.IRoutes)
}

// Serve implements server.Server interface.
func (s *Server) Serve() error {
	_ = "STUB: not implemented"
	// s.Gin.StdLogger = xlog.Jupiter().StdLog()
	return nil
}

// Stop implements server.Server interface
// it will terminate gin server immediately
func (s *Server) Stop() error { _ = "STUB: not implemented"; return nil }

// GracefulStop implements server.Server interface
// it will stop gin server gracefully
func (s *Server) GracefulStop(ctx context.Context) error { _ = "STUB: not implemented"; return nil }

// Info returns server info, used by governor and consumer balancer
func (s *Server) Info() *server.ServiceInfo { _ = "STUB: not implemented"; return nil }

// info.Name = info.Name + "." + ModName

func (s *Server) Healthz() bool { _ = "STUB: not implemented"; return false }
