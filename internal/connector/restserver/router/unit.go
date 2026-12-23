package router

import (
	"fmt"

	"github.com/Vazul15/go-lib-restserver"
)

// New creates a Router.
func New(
	getPackAvailability restserver.IEndpoint,
	getProductAvailability restserver.IEndpoint,
	createStockReceipt restserver.IEndpoint,
	getStockReceipt restserver.IEndpoint,
	getPackSummary restserver.IEndpoint,
) (*Router, error) {
	if getPackAvailability == nil {
		return nil, fmt.Errorf("router: get pack availability endpoint must not be nil")
	}
	if getProductAvailability == nil {
		return nil, fmt.Errorf("router: get product availability endpoint must not be nil")
	}
	if createStockReceipt == nil || getStockReceipt == nil || getPackSummary == nil {
		return nil, fmt.Errorf("router: stock receipt endpoints must not be nil")
	}
	return &Router{
		getPackAvailability:    getPackAvailability,
		getProductAvailability: getProductAvailability,
		createStockReceipt:     createStockReceipt,
		getStockReceipt:        getStockReceipt,
		getPackSummary:         getPackSummary,
	}, nil
}

// MustNew creates a Router and panics if initialization fails.
func MustNew(
	getPackAvailability restserver.IEndpoint,
	getProductAvailability restserver.IEndpoint,
	createStockReceipt restserver.IEndpoint,
	getStockReceipt restserver.IEndpoint,
	getPackSummary restserver.IEndpoint,
) *Router {

	r, err := New(
		getPackAvailability,
		getProductAvailability,
		createStockReceipt,
		getStockReceipt,
		getPackSummary,
	)
	if err != nil {
		panic(err)
	}
	return r
}
