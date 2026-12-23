package restserver

import (
	"fmt"
	"net/http"
	"reflect"
	"strings"

	"github.com/gin-gonic/gin"
)

const ginChainLimit = 63

// RegisterRoute adds a typed endpoint and its route-local middleware before Entry.
func (s *Server) RegisterRoute(method, path string, endpoint IEndpoint, middlewares ...IMiddleware) error {
	s.wiring.Lock()
	defer s.wiring.Unlock()
	if s.entryStarted {
		return ErrLifecycle
	}
	if method == "" || strings.ContainsFunc(method, func(character rune) bool { return character < 'A' || character > 'Z' }) || !strings.HasPrefix(path, "/") || isNilInput(endpoint) {
		return fmt.Errorf("%w: invalid route method, path or endpoint", ErrConfiguration)
	}
	handlers, err := s.typedMiddleware(middlewares)
	if err != nil {
		return err
	}
	return registerWithGin(func() { s.engine.Handle(method, path, append(handlers, endpoint.Endpoint)...) })
}

// RegisterMiddleware adds global middleware to subsequently registered routes.
func (s *Server) RegisterMiddleware(middlewares ...IMiddleware) error {
	s.wiring.Lock()
	defer s.wiring.Unlock()
	if s.entryStarted {
		return ErrLifecycle
	}
	if len(middlewares) == 0 {
		return nil
	}
	handlers, err := s.typedMiddleware(middlewares)
	if err != nil {
		return err
	}
	return registerWithGin(func() { s.engine.Use(handlers...) })
}

func (s *Server) typedMiddleware(middlewares []IMiddleware) ([]gin.HandlerFunc, error) {
	if len(s.engine.Handlers)+len(middlewares)+1 >= ginChainLimit {
		return nil, fmt.Errorf("%w: handler chain too long", ErrConfiguration)
	}
	handlers := make([]gin.HandlerFunc, 0, len(middlewares)+1)
	for index, middleware := range middlewares {
		if isNilInput(middleware) {
			return nil, fmt.Errorf("%w: nil middleware at index %d", ErrConfiguration, index)
		}
		handlers = append(handlers, middleware.Middleware)
	}
	return handlers, nil
}

func registerWithGin(register func()) (err error) {
	defer func() {
		if recover() != nil {
			err = fmt.Errorf("%w: Gin registration failed; discard the server", ErrConfiguration)
		}
	}()
	register()
	return nil
}

// MountHTTP mounts an HTTP handler for GET and HEAD at each path. The handler
// receives a cloned request with URL.Path set to the configured path, without
// the Gin group prefix. RequestURI remains unchanged. Call before serving and
// avoid conflicts with existing routes: Gin may panic on conflicts, and route
// registration is not transactional.
func MountHTTP(router gin.IRouter, paths []string, handler http.Handler) error {
	if isNilInput(router) {
		return fmt.Errorf("restserver: HTTP mount router must not be nil")
	}
	if isNilInput(handler) {
		return fmt.Errorf("restserver: HTTP mount handler must not be nil")
	}
	if len(paths) == 0 {
		return fmt.Errorf("restserver: at least one HTTP mount path is required")
	}
	seen := make(map[string]struct{}, len(paths))
	for index, endpoint := range paths {
		if !literalHTTPPath(endpoint) {
			return fmt.Errorf("restserver: invalid HTTP mount path at index %d: %q", index, endpoint)
		}
		if _, duplicate := seen[endpoint]; duplicate {
			return fmt.Errorf("restserver: duplicate HTTP mount path %q", endpoint)
		}
		seen[endpoint] = struct{}{}
	}
	for _, endpoint := range paths {
		serve := func(ctx *gin.Context) {
			request := ctx.Request.Clone(ctx.Request.Context())
			request.URL.Path = endpoint
			request.URL.RawPath = ""
			handler.ServeHTTP(ctx.Writer, request)
		}
		router.GET(endpoint, serve)
		router.HEAD(endpoint, serve)
	}
	return nil
}

func isNilInput(input any) bool {
	if input == nil {
		return true
	}
	value := reflect.ValueOf(input)
	switch value.Kind() {
	case reflect.Chan, reflect.Func, reflect.Interface, reflect.Map, reflect.Pointer, reflect.Slice:
		return value.IsNil()
	default:
		return false
	}
}
