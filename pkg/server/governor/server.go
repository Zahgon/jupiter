package governor

import (
	"context"
	"net"
	"net/http"

	"github.com/douyu/jupiter/pkg/server"
)

// Server ...
type Server struct {
	*http.Server
	listener net.Listener
	*Config
}

func newServer(config *Config) *Server { _ = "STUB: not implemented"; return nil }

// Serve ..
func (s *Server) Serve() error { _ = "STUB: not implemented"; return nil }

// Stop ..
func (s *Server) Stop() error { _ = "STUB: not implemented"; return nil }

// GracefulStop ..
func (s *Server) GracefulStop(ctx context.Context) error { _ = "STUB: not implemented"; return nil }

// Healthz
// TODO(roamerlv):
func (s *Server) Healthz() bool {
	_ = "STUB: not implemented"

	// Info ..
	return false
}

func (s *Server) Info() *server.ServiceInfo { _ = "STUB: not implemented"; return nil }

// info.Name = info.Name + "." + ModName
