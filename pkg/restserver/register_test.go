package restserver

import (
	"context"
	"errors"
	"net/http"
	"net/http/httptest"
	"slices"
	"testing"

	"github.com/gin-gonic/gin"
)

type typedEndpoint func(*gin.Context)

func (endpoint typedEndpoint) Endpoint(ctx *gin.Context) { endpoint(ctx) }

type typedMiddleware func(*gin.Context)

func (middleware typedMiddleware) Middleware(ctx *gin.Context) { middleware(ctx) }

func TestTypedRegistration(test *testing.T) {
	server := MustNew(NewConfig())
	var order []string
	record := func(name string) typedMiddleware {
		return func(*gin.Context) { order = append(order, name) }
	}
	endpoint := typedEndpoint(func(ctx *gin.Context) {
		order = append(order, "endpoint")
		ctx.Status(http.StatusNoContent)
	})
	if err := server.RegisterMiddleware(); err != nil {
		test.Fatal(err)
	}
	if err := server.RegisterMiddleware(record("leaked"), typedMiddleware(nil)); !errors.Is(err, ErrConfiguration) {
		test.Fatalf("typed nil global middleware: %v", err)
	}
	for _, err := range []error{
		server.RegisterRoute("get", "/item", endpoint),
		server.RegisterRoute("GET", "item", endpoint),
		server.RegisterRoute("GET", "/item", typedEndpoint(nil)),
		server.RegisterRoute("GET", "/item", endpoint, record("leaked"), nil),
	} {
		if !errors.Is(err, ErrConfiguration) {
			test.Fatalf("invalid route: %v", err)
		}
	}
	if err := server.RegisterMiddleware(record("global-1"), record("global-2")); err != nil {
		test.Fatal(err)
	}
	if err := server.RegisterRoute("PURGE", "/item/:id", endpoint, record("local")); err != nil {
		test.Fatal(err)
	}
	response := httptest.NewRecorder()
	server.Handler().ServeHTTP(response, httptest.NewRequest("PURGE", "/item/1", nil))
	if response.Code != http.StatusNoContent || !slices.Equal(order, []string{"global-1", "global-2", "local", "endpoint"}) {
		test.Fatalf("status=%d order=%v", response.Code, order)
	}
	if err := server.RegisterRoute("GET", "/blocked", endpoint, typedMiddleware(func(ctx *gin.Context) {
		ctx.AbortWithStatus(http.StatusForbidden)
	})); err != nil {
		test.Fatal(err)
	}
	order = nil
	response = httptest.NewRecorder()
	server.Handler().ServeHTTP(response, httptest.NewRequest("GET", "/blocked", nil))
	if response.Code != http.StatusForbidden || !slices.Equal(order, []string{"global-1", "global-2"}) {
		test.Fatalf("abort status=%d order=%v", response.Code, order)
	}
	for _, conflicting := range []string{"/item/:id", "/item/:name"} {
		if err := server.RegisterRoute("PURGE", conflicting, endpoint); !errors.Is(err, ErrConfiguration) {
			test.Fatalf("Gin conflict not mapped: %v", err)
		}
	}
}

func TestTypedRegistrationCapacityAndLifecycle(test *testing.T) {
	config := NewConfig()
	config.Port = 0
	if _, err := New(config); !errors.Is(err, ErrConfiguration) {
		test.Fatalf("invalid config: %v", err)
	}
	server := MustNew(NewConfig())
	endpoint := typedEndpoint(func(*gin.Context) {})
	middlewares := make([]IMiddleware, ginChainLimit-len(server.engine.Handlers)-1)
	for index := range middlewares {
		middlewares[index] = typedMiddleware(func(*gin.Context) {})
	}
	if err := server.RegisterMiddleware(middlewares...); !errors.Is(err, ErrConfiguration) {
		test.Fatalf("unreserved endpoint slot: %v", err)
	}
	if err := server.RegisterMiddleware(middlewares[:len(middlewares)-1]...); err != nil {
		test.Fatal(err)
	}
	if err := server.RegisterRoute("GET", "/", endpoint, middlewares[0]); !errors.Is(err, ErrConfiguration) {
		test.Fatalf("oversized route: %v", err)
	}
	if err := server.RegisterRoute("GET", "/", endpoint); err != nil {
		test.Fatal(err)
	}
	ctx, cancel := context.WithCancel(context.Background())
	cancel()
	if err := server.Entry(ctx); err != nil {
		test.Fatal(err)
	}
	for _, err := range []error{server.Entry(ctx), server.RegisterMiddleware(), server.RegisterRoute("GET", "/late", endpoint)} {
		if !errors.Is(err, ErrLifecycle) {
			test.Fatalf("late call: %v", err)
		}
	}
}

func TestMountHTTPGroupedPaths(t *testing.T) {
	engine := gin.New()
	router := engine.Group("/internal")
	var forwarded *http.Request
	handler := http.HandlerFunc(func(writer http.ResponseWriter, request *http.Request) {
		forwarded = request
		writer.WriteHeader(http.StatusNoContent)
	})
	paths := []string{"/health/ready", "/metrics"}
	if err := MountHTTP(router, paths, handler); err != nil {
		t.Fatal(err)
	}
	for _, endpoint := range paths {
		assertMountForwarded(t, engine, endpoint, &forwarded)
		assertMountNotFound(t, engine, endpoint)
	}
}

func assertMountForwarded(t *testing.T, engine *gin.Engine, endpoint string, forwarded **http.Request) {
	t.Helper()
	for _, method := range []string{http.MethodGet, http.MethodHead} {
		original := httptest.NewRequest(method, "/internal"+endpoint+"?marker=kept", nil)
		original.URL.RawPath = "/internal" + endpoint
		response := httptest.NewRecorder()
		*forwarded = nil
		engine.ServeHTTP(response, original)
		got := *forwarded
		if response.Code != http.StatusNoContent || got == nil || got == original {
			t.Fatalf("%s %s: unexpected response or forwarded request: %d, %v", method, endpoint, response.Code, got)
		}
		if got.Method != method || got.Context() != original.Context() || got.URL.Path != endpoint || got.URL.RawPath != "" || got.URL.Query().Get("marker") != "kept" {
			t.Fatalf("unexpected forwarded request: %v", got)
		}
		if original.URL.Path != "/internal"+endpoint || original.URL.RawPath != original.URL.Path {
			t.Fatalf("mount mutated the original URL: %v", original.URL)
		}
	}
}

func assertMountNotFound(t *testing.T, engine *gin.Engine, endpoint string) {
	t.Helper()
	for _, request := range []*http.Request{
		httptest.NewRequest(http.MethodGet, endpoint, nil),
		httptest.NewRequest(http.MethodPost, "/internal"+endpoint, nil),
	} {
		response := httptest.NewRecorder()
		engine.ServeHTTP(response, request)
		if response.Code != http.StatusNotFound {
			t.Fatalf("unexpected route for %s %s: %d", request.Method, request.URL.Path, response.Code)
		}
	}
}

func TestMountHTTPRejectsInvalidInputs(t *testing.T) {
	engine := gin.New()
	var nilRouter *gin.RouterGroup
	var nilHandler http.HandlerFunc
	handler := http.HandlerFunc(func(http.ResponseWriter, *http.Request) {})
	for _, input := range []struct {
		name    string
		router  gin.IRouter
		paths   []string
		handler http.Handler
	}{
		{"nil router", nil, []string{"/ready"}, handler},
		{"typed nil router", nilRouter, []string{"/ready"}, handler},
		{"nil handler", engine, []string{"/ready"}, nil},
		{"typed nil handler", engine, []string{"/ready"}, nilHandler},
		{"no paths", engine, nil, handler},
		{"empty path after valid path", engine, []string{"/ready", ""}, handler},
		{"duplicate", engine, []string{"/ready", "/ready"}, handler},
		{"relative", engine, []string{"/ready", "metrics"}, handler},
		{"noncanonical", engine, []string{"/ready", "/ops/../metrics"}, handler},
		{"parameter", engine, []string{"/ready", "/:id"}, handler},
		{"wildcard", engine, []string{"/ready", "/*path"}, handler},
		{"query", engine, []string{"/ready", "/metrics?x=1"}, handler},
		{"fragment", engine, []string{"/ready", "/metrics#x"}, handler},
		{"escape", engine, []string{"/ready", "/%6detrics"}, handler},
	} {
		t.Run(input.name, func(t *testing.T) {
			if MountHTTP(input.router, input.paths, input.handler) == nil {
				t.Fatal("expected invalid mount to fail")
			}
		})
	}
	if routes := engine.Routes(); len(routes) != 0 {
		t.Fatalf("invalid mounts left routes installed: %v", routes)
	}
}
