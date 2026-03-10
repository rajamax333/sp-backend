package routes

import (
	"sp-shop-be/controllers"

	"github.com/gin-gonic/gin"
)

// SetupProductRoutes sets up all product-related routes
func SetupProductRoutes(router *gin.RouterGroup) {
	productController := controllers.NewProductController()

	productGroup := router.Group("/products")
	{
		productGroup.GET("", productController.GetAllProducts)           // Supports ?brand=X or ?category=Y
		productGroup.GET("/:id", productController.GetProductByID)
		productGroup.POST("", productController.CreateProduct)
		productGroup.PUT("/:id", productController.UpdateProduct)
		productGroup.DELETE("/:id", productController.DeleteProduct)
	}
}

