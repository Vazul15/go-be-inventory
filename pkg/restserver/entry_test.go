package restserver

import (
	"context"
	"errors"
	"fmt"
	"io"
	"net"
	"net/http"
	"strings"
	"testing"
	"time"

	"github.com/gin-gonic/gin"
)

// findFreePort asks the OS for an unused TCP port, so this test doesn't
// collide with a real service already bound to a fixed port.
func findFreePort(t *testing.T) int {
	t.Helper()
	l, err := net.Listen("tcp", "127.0.0.1:0")
	if err != nil {
		t.Fatalf("finding free port: %v", err)
	}
	defer l.Close()
	return l.Addr().(*net.TCPAddr).Port
}

func TestServer_Entry_ServesAndShutsDownGracefully(t *testing.T) {
	port := findFreePort(t)
	cfg := validConfig()
	cfg.Port = port
	cfg.Application = "entry-test"
	cfg.ShutdownTimeout = 2 * time.Second
	srv := MustNew(cfg)
	srv.Router().GET("/business", func(ctx *gin.Context) { ctx.Status(http.StatusOK) })

	ctx, cancel := context.WithCancel(context.Background())
	defer cancel()
	entryErr := make(chan error, 1)
	go func() { entryErr <- srv.Entry(ctx) }()

	addr := fmt.Sprintf("http://127.0.0.1:%d%s", port, "/business")
	if err := waitUntilServing(addr); err != nil {
		cancel()
		t.Fatalf("server did not start serving: %v", err)
	}
	resp, err := http.Get(addr)
	if err != nil {
		cancel()
		t.Fatalf("GET %s: %v", addr, err)
	}
	_, _ = io.Copy(io.Discard, resp.Body)
	_ = resp.Body.Close()
	if resp.StatusCode != http.StatusOK {
		cancel()
		t.Fatalf("status = %d, want 200", resp.StatusCode)
	}

	cancel()
	select {
	case err := <-entryErr:
		if err != nil {
			t.Fatalf("Entry() error = %v, want nil (clean shutdown)", err)
		}
	case <-time.After(3 * time.Second):
		t.Fatal("Entry() did not return within the shutdown timeout")
	}
	if err := srv.Entry(context.Background()); !errors.Is(err, ErrLifecycle) {
		t.Fatalf("second Entry() error = %v, want single-run error", err)
	}
}

func TestServer_Entry_ReturnsListenError(t *testing.T) {
	listener, err := net.Listen("tcp", ":0")
	if err != nil {
		t.Fatalf("reserving listen port: %v", err)
	}
	defer listener.Close()

	port := listener.Addr().(*net.TCPAddr).Port
	cfg := validConfig()
	cfg.Port = port
	cfg.Application = "entry-listen-error-test"
	cfg.ShutdownTimeout = time.Second
	srv := MustNew(cfg)

	err = srv.Entry(context.Background())
	if err == nil {
		t.Fatal("Entry() error = nil, want listen error")
	}
	if !strings.Contains(err.Error(), "http server") {
		t.Fatalf("Entry() error = %q, want http server context", err)
	}
}

func TestServer_Entry_ClosesStuckHandlersAfterShutdownTimeout(t *testing.T) {
	port := findFreePort(t)
	cfg := validConfig()
	cfg.Port = port
	cfg.Application = "entry-timeout-test"
	cfg.ShutdownTimeout = 100 * time.Millisecond
	srv := MustNew(cfg)

	started := make(chan struct{})
	release := make(chan struct{})
	defer close(release)
	srv.Router().GET("/blocked", func(c *gin.Context) {
		close(started)
		<-release
		c.Status(http.StatusOK)
	})

	ctx, cancel := context.WithCancel(context.Background())
	defer cancel()
	entryErr := make(chan error, 1)
	go func() { entryErr <- srv.Entry(ctx) }()

	baseAddr := fmt.Sprintf("http://127.0.0.1:%d", port)
	if err := waitUntilServing(baseAddr + "/business"); err != nil {
		cancel()
		t.Fatalf("server did not start serving: %v", err)
	}

	requestErr := make(chan error, 1)
	go func() {
		resp, err := http.Get(baseAddr + "/blocked")
		if err == nil {
			_, _ = io.Copy(io.Discard, resp.Body)
			_ = resp.Body.Close()
		}
		requestErr <- err
	}()

	select {
	case <-started:
	case <-time.After(time.Second):
		cancel()
		t.Fatal("blocked handler did not start")
	}

	cancel()
	select {
	case err := <-entryErr:
		if err == nil {
			t.Fatal("Entry() error = nil, want shutdown timeout error")
		}
		if !errors.Is(err, context.DeadlineExceeded) {
			t.Fatalf("Entry() error = %v, want context deadline exceeded", err)
		}
	case <-time.After(2 * time.Second):
		t.Fatal("Entry() did not return after forcing the stuck handler closed")
	}

	release <- struct{}{}
	select {
	case <-requestErr:
	case <-time.After(time.Second):
		t.Fatal("blocked request did not finish after handler release")
	}
}

// waitUntilServing polls addr until it responds or the deadline passes,
// since Entry's ListenAndServe goroutine starts asynchronously.
func waitUntilServing(addr string) error {
	deadline := time.Now().Add(2 * time.Second)
	var lastErr error
	for time.Now().Before(deadline) {
		resp, err := http.Get(addr)
		if err == nil {
			_, _ = io.Copy(io.Discard, resp.Body)
			_ = resp.Body.Close()
			return nil
		}
		lastErr = err
		time.Sleep(10 * time.Millisecond)
	}
	return lastErr
}
