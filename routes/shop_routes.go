package routes

import (
	"sp-shop-be/controllers"

	"github.com/gin-gonic/gin"
)

// SetupShopRoutes sets up all shop-related routes
func SetupShopRoutes(router *gin.RouterGroup) {
	shopController := controllers.NewShopController()

	shopGroup := router.Group("/shops")
	{
		shopGroup.GET("", shopController.GetAllShops)
		shopGroup.GET("/:id", shopController.GetShopByID)
		shopGroup.POST("", shopController.CreateShop)
		shopGroup.PUT("/:id", shopController.UpdateShop)
		shopGroup.DELETE("/:id", shopController.DeleteShop)
	}
}

