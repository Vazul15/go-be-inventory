package router

import (
	"github.com/Vazul15/go-lib-restserver"

	"github.com/gin-gonic/gin"
)

const (
	inventoryBasePath = "/api/inventory"
	availabilityPath  = "/availability"
	reservationsPath  = "/reservations"
	packsPath         = "/packs"
	productsPath      = "/products"
)

type Router struct {
	// Storefront
	getPackAvailability    restserver.IEndpoint
	getProductAvailability restserver.IEndpoint
	createStockReceipt     restserver.IEndpoint
	getStockReceipt        restserver.IEndpoint
	getPackSummary         restserver.IEndpoint

	// Reservations
	// createReservation       *endpoint.CreateReservation
	// getReservation          *endpoint.GetReservation
	// releaseReservation      *endpoint.ReleaseReservation
	// confirmReservation      *endpoint.ConfirmReservation

	// Stock management
	// getPackStock         *endpoint.GetPackStock
	// setPackStock         *endpoint.SetPackStock
	// restockPack          *endpoint.RestockPack
	// removePackStock      *endpoint.RemovePackStock
	// listPackMovements    *endpoint.ListPackMovements
	// listLowStock            *endpoint.ListLowStock
}

func (r *Router) Register(rg gin.IRouter) {
	inventory := rg.Group(inventoryBasePath)

	// Storefront
	inventory.GET(availabilityPath+packsPath+"/:pack_public_id", r.getPackAvailability.Endpoint)
	inventory.GET(availabilityPath+productsPath+"/:product_public_id", r.getProductAvailability.Endpoint)

	// Reservation
	//inventory.POST(reservationsPath,r.createReservation.Endpoint)
	//inventory.GET(reservationsPath + "/:reservation_public_id",r.getReservation.Endpoint)
	//inventory.DELETE(reservationsPath + "/:reservation_public_id",r.releaseReservation.Endpoint)
	//inventory.POST(reservationsPath + "/:reservation_public_id/confirm",r.confirmReservation.Endpoint)

	// Stock management
	inventory.POST("/stock-receipts", r.createStockReceipt.Endpoint)
	inventory.GET("/stock-receipts/:receipt_public_id", r.getStockReceipt.Endpoint)
	inventory.GET("/packs/:pack_public_id/procurement-summary", r.getPackSummary.Endpoint)
	// inventory.GET("/packs/:pack_public_id",r.getPackStock.Endpoint)
	// inventory.PUT("/packs/:pack_public_id/stock",r.setPackStock.Endpoint)
	// inventory.POST("/packs/:pack_public_id/restock",r.restockPack.Endpoint)
	// inventory.POST("/packs/:pack_public_id/remove",r.removePackStock.Endpoint)
	// inventory.GET("/packs/:pack_public_id/movements",r.listPackMovements.Endpoint)
	// inventory.GET("/low-stock",r.listLowStock.Endpoint)
}
