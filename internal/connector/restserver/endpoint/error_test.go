package endpoint_test

import (
	"context"
	"errors"
	"fmt"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"github.com/gin-gonic/gin"
	"github.com/google/uuid"

	"inventory/internal/connector/restserver/endpoint/availability/get_product_availability"
	"inventory/internal/model"
	"inventory/internal/model/apierror"
	availabilityModel "inventory/internal/model/availability"
)

type availabilityHandlerStub struct {
	err error
}

func (stub availabilityHandlerStub) GetProductAvailability(context.Context, uuid.UUID) (availabilityModel.ProductAvailabilityRes, error) {
	return availabilityModel.ProductAvailabilityRes{}, stub.err
}

func TestRespondErrorMapsErrorsToStatus(t *testing.T) {
	gin.SetMode(gin.TestMode)

	tests := []struct {
		name       string
		err        error
		wantStatus int
		leakedText string
	}{
		{"not found", model.ErrNotFound, http.StatusNotFound, ""},
		{"invalid product", fmt.Errorf("%w: price must be greater than zero", model.ErrInvalidPack), http.StatusBadRequest, ""},
		{"conflict", apierror.Conflict("a pack with this sku already exists"), http.StatusConflict, ""},
		{"unknown", errors.New("pq: connection refused to 10.0.0.5"), http.StatusInternalServerError, "10.0.0.5"},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			endpoint := get_product_availability.MustNew(availabilityHandlerStub{err: tt.err})
			engine := gin.New()
			engine.GET("/:product_public_id", endpoint.Endpoint)

			rec := httptest.NewRecorder()
			engine.ServeHTTP(rec, httptest.NewRequest(http.MethodGet, "/00000000-0000-4000-8000-000000000001", nil))

			if rec.Code != tt.wantStatus {
				t.Fatalf("status = %d, want %d (body %s)", rec.Code, tt.wantStatus, rec.Body.String())
			}
			if tt.leakedText != "" && strings.Contains(rec.Body.String(), tt.leakedText) {
				t.Fatalf("response leaked internal detail %q: %s", tt.leakedText, rec.Body.String())
			}
		})
	}
}

func TestGetProductAvailabilityDoesNotRequireRequestBody(t *testing.T) {
	gin.SetMode(gin.TestMode)
	endpoint := get_product_availability.MustNew(availabilityHandlerStub{})
	engine := gin.New()
	engine.GET("/:product_public_id", endpoint.Endpoint)

	rec := httptest.NewRecorder()
	engine.ServeHTTP(rec, httptest.NewRequest(http.MethodGet, "/00000000-0000-4000-8000-000000000001", nil))

	if rec.Code != http.StatusOK {
		t.Fatalf("status = %d, want %d", rec.Code, http.StatusOK)
	}
}
