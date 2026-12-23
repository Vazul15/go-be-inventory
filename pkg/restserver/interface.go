package restserver

import (
	"context"
	"net/http"

	"github.com/gin-gonic/gin"
)

// IServer is the business HTTP server contract.
type IServer interface {
	RegisterRoute(method, path string, endpoint IEndpoint, middlewares ...IMiddleware) error
	RegisterMiddleware(middlewares ...IMiddleware) error
	Router() gin.IRouter
	Handler() http.Handler
	Entry(context.Context) error
}

var _ IServer = (*Server)(nil)

// IEndpoint is implemented by a single application control point: a type
// whose own Endpoint method IS the gin.HandlerFunc that runs when a route
// bound to it is hit. A
// dispatcher-connector's own router unit (see doc.go) depends on this
// interface directly, so its route tree can reference e.Endpoint at the
// exact call site building that tree — no separate registration
// indirection, no back-reference into this package's own types.
type IEndpoint interface { // NOSONAR: company Go standard requires I-prefixed interface names
	Endpoint(c *gin.Context)
}

// IMiddleware follows the same shape as IEndpoint: a type whose own
// Middleware method IS the gin.HandlerFunc mounted ahead of one or more
// Endpoints on a route. The distinct method name (Middleware, not
// Endpoint) exists purely so a reader/reviewer can tell the two roles
// apart at the route-tree call site — the underlying shape is identical.
type IMiddleware interface { // NOSONAR: company Go standard requires I-prefixed interface names
	Middleware(c *gin.Context)
}
