package restserver

import (
	"net/http"
	"net/http/httptest"
	"os"
	"testing"
	"time"

	"github.com/gin-gonic/gin"
	"github.com/prometheus/client_golang/prometheus"
	dto "github.com/prometheus/client_model/go"
)

func TestMain(m *testing.M) {
	gin.SetMode(gin.TestMode)
	os.Exit(m.Run())
}

func testConfig(t *testing.T) Config {
	t.Helper()
	return validConfig()
}

func TestNew_HTTPMetricsUseBoundedLabelsAndRecoveredStatus(t *testing.T) {
	registry := prometheus.NewRegistry()
	registerer := prometheus.WrapRegistererWith(prometheus.Labels{"application": "svc"}, registry)
	srv, err := New(testConfig(t), WithMetricsRegisterer(registerer))
	if err != nil {
		t.Fatalf("New() error = %v", err)
	}
	srv.Router().GET("/items/:itemID", func(c *gin.Context) { c.Status(http.StatusCreated) })
	srv.Router().GET("/panic", func(*gin.Context) { panic("private panic detail") })
	handler := srv.Handler()

	if rec := serveHTTP(handler, http.MethodGet, "/items/account-123"); rec.Code != http.StatusCreated {
		t.Fatalf("parameterized route status = %d, want 201", rec.Code)
	}
	if rec := serveHTTP(handler, "PURGE", "/private/account-123?token=secret"); rec.Code != http.StatusNotFound {
		t.Fatalf("unmatched route status = %d, want 404", rec.Code)
	}
	if rec := serveHTTP(handler, http.MethodGet, "/panic"); rec.Code != http.StatusInternalServerError {
		t.Fatalf("panic route status = %d, want 500", rec.Code)
	}
	gathered, err := registry.Gather()
	if err != nil {
		t.Fatal(err)
	}
	families := make(map[string]*dto.MetricFamily, len(gathered))
	for _, family := range gathered {
		families[family.GetName()] = family
	}
	if len(families) != 3 {
		t.Fatalf("expected only three business HTTP metric families, got %v", families)
	}
	requests := families["http_server_requests_total"]
	duration := families["http_server_request_duration_seconds"]
	for _, test := range []struct {
		name   string
		labels map[string]string
	}{
		{name: "parameterized", labels: map[string]string{"application": "svc", "method": "GET", "route": "/items/:itemID", "code": "201"}},
		{name: "unmatched", labels: map[string]string{"application": "svc", "method": "OTHER", "route": "unmatched", "code": "404"}},
		{name: "panic", labels: map[string]string{"application": "svc", "method": "GET", "route": "/panic", "code": "500"}},
	} {
		t.Run(test.name, func(t *testing.T) {
			counter := findMetricWithLabels(requests, test.labels)
			if counter == nil || counter.GetCounter().GetValue() != 1 {
				t.Errorf("request metric labels %v missing or count != 1", test.labels)
			}
			histogram := findMetricWithLabels(duration, test.labels)
			if histogram == nil || histogram.GetHistogram().GetSampleCount() != 1 {
				t.Errorf("duration metric labels %v missing or count != 1", test.labels)
			}
		})
	}
	if len(requests.GetMetric()) != 3 || len(duration.GetMetric()) != 3 {
		t.Error("unexpected request or duration series")
	}
	if got := inFlightGauge(t, registry); got != 0 {
		t.Errorf("requests in flight after requests = %v, want 0", got)
	}
}

func TestNew_HTTPMetricsTrackHeldRequests(t *testing.T) {
	registry := prometheus.NewRegistry()
	srv, err := New(testConfig(t), WithMetricsRegisterer(registry))
	if err != nil {
		t.Fatalf("New() error = %v", err)
	}
	started := make(chan struct{})
	release := make(chan struct{})
	srv.Router().GET("/blocked", func(c *gin.Context) {
		close(started)
		<-release
		c.Status(http.StatusOK)
	})
	handler := srv.Handler()
	requestDone := make(chan *httptest.ResponseRecorder, 1)
	go func() { requestDone <- serveRequest(handler, "/blocked") }()
	select {
	case <-started:
	case <-time.After(time.Second):
		close(release)
		t.Fatal("blocked request did not start")
	}
	if got := inFlightGauge(t, registry); got != 1 {
		close(release)
		t.Fatalf("requests in flight = %v while held, want 1", got)
	}
	close(release)
	select {
	case rec := <-requestDone:
		if rec.Code != http.StatusOK {
			t.Fatalf("blocked request status = %d, want 200", rec.Code)
		}
	case <-time.After(time.Second):
		t.Fatal("blocked request did not finish")
	}
	if got := inFlightGauge(t, registry); got != 0 {
		t.Errorf("requests in flight after release = %v, want 0", got)
	}
}

func TestNew_WithMetricsRegistererRejectsNil(t *testing.T) {
	var typedNil *prometheus.Registry
	for _, registerer := range []prometheus.Registerer{nil, typedNil} {
		if _, err := New(testConfig(t), WithMetricsRegisterer(registerer)); err == nil {
			t.Error("New() accepted a nil registerer")
		}
	}
}

func TestNewOptionsAndHTTPCodeBoundaries(t *testing.T) {
	if _, err := New(testConfig(t), nil); err == nil {
		t.Error("New() accepted nil option")
	}
	defer func() {
		if recover() == nil {
			t.Error("MustNew() did not panic for invalid option")
		}
	}()
	for _, test := range []struct {
		code int
		want string
	}{
		{99, "other"}, {100, "100"}, {599, "599"}, {600, "other"},
	} {
		if got := boundedHTTPCode(test.code); got != test.want {
			t.Errorf("boundedHTTPCode(%d) = %q, want %q", test.code, got, test.want)
		}
	}
	MustNew(testConfig(t), nil)
}

func serveRequest(handler http.Handler, path string) *httptest.ResponseRecorder {
	return serveHTTP(handler, http.MethodGet, path)
}

func serveHTTP(handler http.Handler, method, path string) *httptest.ResponseRecorder {
	req := httptest.NewRequest(method, path, nil)
	rec := httptest.NewRecorder()
	handler.ServeHTTP(rec, req)
	return rec
}

func findMetricWithLabels(family *dto.MetricFamily, want map[string]string) *dto.Metric {
	if family == nil {
		return nil
	}
	for _, metric := range family.Metric {
		labels := make(map[string]string, len(metric.Label))
		for _, label := range metric.Label {
			labels[label.GetName()] = label.GetValue()
		}
		if len(labels) != len(want) {
			continue
		}
		matches := true
		for name, value := range want {
			if labels[name] != value {
				matches = false
				break
			}
		}
		if matches {
			return metric
		}
	}
	return nil
}

func inFlightGauge(t *testing.T, registry *prometheus.Registry) float64 {
	t.Helper()
	families, err := registry.Gather()
	if err != nil {
		t.Fatalf("gather HTTP metrics: %v", err)
	}
	for _, family := range families {
		if family.GetName() == "http_server_requests_in_flight" && len(family.Metric) == 1 {
			return family.Metric[0].GetGauge().GetValue()
		}
	}
	t.Fatal("http_server_requests_in_flight metric is missing")
	return 0
}

func TestNew_InvalidConfig(t *testing.T) {
	cfg := validConfig()
	cfg.Port = 0
	if _, err := New(cfg); err == nil {
		t.Error("New() with Port=0 error = nil, want a validation error")
	}
}

func TestServer_RouterMountsCustomRoutes(t *testing.T) {
	srv := MustNew(testConfig(t))
	called := false
	srv.Router().GET("/probe", func(c *gin.Context) {
		called = true
		c.Status(http.StatusOK)
	})

	req := httptest.NewRequest(http.MethodGet, "/probe", nil)
	rec := httptest.NewRecorder()
	srv.Handler().ServeHTTP(rec, req)

	if rec.Code != http.StatusOK {
		t.Fatalf("status = %d, want 200", rec.Code)
	}
	if !called {
		t.Error("registered handler was not invoked")
	}
}

func TestServer_RouterLeavesMonitoringRoutesAvailable(t *testing.T) {
	paths := []string{"/health/ready", "/health/live", "/health/startup", "/metrics"}
	unmounted := MustNew(testConfig(t))
	for _, route := range paths {
		if got := serveRequest(unmounted.Handler(), route).Code; got != http.StatusNotFound {
			t.Fatalf("unmounted GET %s = %d, want 404", route, got)
		}
	}
	mounted := MustNew(testConfig(t))
	for _, route := range paths {
		mounted.Router().GET(route, func(ctx *gin.Context) { ctx.Status(http.StatusNoContent) })
	}
	for _, route := range paths {
		if got := serveRequest(mounted.Handler(), route).Code; got != http.StatusNoContent {
			t.Errorf("mounted GET %s = %d, want 204", route, got)
		}
	}
}
