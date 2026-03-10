package routes

import (
	"sp-shop-be/controllers"

	"github.com/gin-gonic/gin"
)

// SetupAuthRoutes sets up all authentication-related routes
func SetupAuthRoutes(router *gin.RouterGroup) {
	authController := controllers.NewAuthController()

	authGroup := router.Group("/auth")
	{
		authGroup.POST("/login", authController.Login)
	}
}

