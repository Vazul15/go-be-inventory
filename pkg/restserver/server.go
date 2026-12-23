package restserver

import (
	"net/http"
	"sync"
	"sync/atomic"

	"github.com/gin-gonic/gin"
)

// Server wraps the shared *gin.Engine that every application control point
// (dispatcher-connector Endpoint) registers its routes onto, plus the
// Config it was built from.
type Server struct {
	cfg          Config
	engine       *gin.Engine
	wiring       sync.Mutex
	entryStarted bool
	serving      atomic.Bool
}

func (s *Server) Serving() bool { return s.serving.Load() }

// Router returns the Gin router so callers can mount routes before serving.
func (s *Server) Router() gin.IRouter {
	return s.engine
}

// Handler returns the http.Handler Entry serves, exposed separately so
// callers (notably tests) can drive requests through the full engine
// without going through a real listener.
func (s *Server) Handler() http.Handler {
	return s.engine
}
