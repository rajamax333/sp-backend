package routes

import (
	"sp-shop-be/controllers"

	"github.com/gin-gonic/gin"
)

// SetupShopProductRoutes sets up all shop-product relationship routes
func SetupShopProductRoutes(router *gin.RouterGroup) {
	shopProductController := controllers.NewShopProductController()

	shopProductGroup := router.Group("/shop-products")
	{
		// Get all shop-product relationships
		shopProductGroup.GET("", shopProductController.GetAllShopProducts)

		// Shop-specific product routes
		shopProductGroup.GET("/shop/:shopId/products", shopProductController.GetProductsByShop)
		shopProductGroup.POST("/shop/:shopId/product/:productId", shopProductController.AddProductToShop)
		shopProductGroup.DELETE("/shop/:shopId/product/:productId", shopProductController.RemoveProductFromShop)

		// Product-specific shop routes
		shopProductGroup.GET("/product/:productId/shops", shopProductController.GetShopsByProduct)
	}
}
