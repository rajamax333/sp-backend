package routes

import (
	"sp-shop-be/controllers"

	"github.com/gin-gonic/gin"
)

// SetupBrandRoutes configures brand-related routes
func SetupBrandRoutes(rg *gin.RouterGroup) {
	brandController := controllers.NewBrandController()

	brands := rg.Group("/brands")
	{
		brands.GET("", brandController.GetAllBrands)           // GET /api/v1/brands
		brands.GET("/:id", brandController.GetBrandByID)       // GET /api/v1/brands/:id
		brands.POST("", brandController.CreateBrand)           // POST /api/v1/brands
		brands.PUT("/:id", brandController.UpdateBrand)        // PUT /api/v1/brands/:id
		brands.DELETE("/:id", brandController.DeleteBrand)     // DELETE /api/v1/brands/:id (soft delete)
		brands.DELETE("/:id/hard", brandController.HardDeleteBrand) // DELETE /api/v1/brands/:id/hard (permanent)
	}
}

