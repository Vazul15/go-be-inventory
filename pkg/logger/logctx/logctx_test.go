package logctx

import (
	"context"
	"net/http"
	"regexp"
	"strings"
	"testing"
)

func TestContext(t *testing.T) {
	for _, pair := range []struct {
		with func(context.Context, string) context.Context
		get  func(context.Context) (string, bool)
	}{{WithCorrelationID, GetCorrelationID}, {WithRequestID, GetRequestID}} {
		for _, ctx := range []context.Context{nil, t.Context(), pair.with(nil, "")} {
			if id, present := pair.get(ctx); id != "" || present {
				t.Fatalf("expected absent ID, got %q (%t)", id, present)
			}
		}
		if id, present := pair.get(pair.with(nil, "example")); id != "example" || !present {
			t.Fatalf("expected present ID, got %q (%t)", id, present)
		}
	}
}

func TestHeaders(t *testing.T) {
	for _, invalid := range []string{"", "a b", "a\r\nb", "id\t", strings.Repeat("a", 129)} {
		if _, ok := SanitizeHeaderID(invalid); ok {
			t.Errorf("accepted %q", invalid)
		}
	}
	if id, ok := SanitizeHeaderID(" example "); !ok || id != "example" {
		t.Fatalf("got %q (%t)", id, ok)
	}
	ctx := WithCorrelationID(WithRequestID(t.Context(), "inbound"), "example")
	header := make(http.Header)
	ExtendHeaders(ctx, nil)
	ExtendHeaders(ctx, header)
	first := header.Get(RequestIDHeaderName)
	ExtendHeaders(ctx, header)
	if header.Get(CorrelationIDHeaderName) != "example" || first == header.Get(RequestIDHeaderName) ||
		!regexp.MustCompile(`^[0-9a-f]{8}-[0-9a-f]{4}-4[0-9a-f]{3}-[89ab][0-9a-f]{3}-[0-9a-f]{12}$`).MatchString(first) {
		t.Fatalf("invalid propagated headers: %v", header)
	}
}

func TestData(t *testing.T) {
	if attr := Data("example"); attr.Key != "metaData" || attr.Value.String() != "example" {
		t.Fatalf("unexpected attribute: %v", attr)
	}
}
