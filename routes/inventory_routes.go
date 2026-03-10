package routes

import (
	"sp-shop-be/controllers"

	"github.com/gin-gonic/gin"
)

// SetupInventoryRoutes sets up all inventory-related routes
func SetupInventoryRoutes(router *gin.RouterGroup) {
	inventoryController := controllers.NewInventoryController()

	inventoryGroup := router.Group("/inventory")
	{
		inventoryGroup.GET("", inventoryController.GetAllInventory)        // Supports ?shop_id=X, ?product_id=Y, ?low_stock=true
		inventoryGroup.GET("/:id", inventoryController.GetInventoryByID)
		inventoryGroup.POST("", inventoryController.CreateInventory)
		inventoryGroup.PUT("/:id", inventoryController.UpdateInventory)
		inventoryGroup.PATCH("/:id/stock", inventoryController.UpdateStock) // Update stock quantity
		inventoryGroup.DELETE("/:id", inventoryController.DeleteInventory)
	}
}

