package router

import (
	"testing"

	"github.com/gin-gonic/gin"
)

type registrationEndpoint struct{}

func (registrationEndpoint) Endpoint(*gin.Context) {}

func TestRegister_RoutesDoNotConflict(t *testing.T) {
	gin.SetMode(gin.TestMode)
	engine := gin.New()

	// Gin panics at registration time on conflicting paths; handlers are never invoked here.
	endpoint := registrationEndpoint{}
	MustNew(endpoint, endpoint, endpoint, endpoint, endpoint).Register(engine)

	want := map[string]bool{
		"GET /api/inventory/availability/packs/:pack_public_id":        true,
		"GET /api/inventory/availability/products/:product_public_id":  true,
		"POST /api/inventory/stock-receipts":                           true,
		"GET /api/inventory/stock-receipts/:receipt_public_id":         true,
		"GET /api/inventory/packs/:pack_public_id/procurement-summary": true,
	}
	for _, route := range engine.Routes() {
		key := route.Method + " " + route.Path
		if !want[key] {
			t.Errorf("unexpected route: %s", key)
		}
		delete(want, key)
	}
	for missing := range want {
		t.Errorf("route not registered: %s", missing)
	}
}
