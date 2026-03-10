package routes

import (
	"sp-shop-be/middleware"

	"github.com/gin-gonic/gin"
)

// SetupRoutes configures all application routes
func SetupRoutes(router *gin.Engine) {
	// Apply global middleware
	router.Use(middleware.CORS())
	router.Use(middleware.Logger())

	// Health check endpoint
	router.GET("/health", func(c *gin.Context) {
		c.JSON(200, gin.H{
			"status":  "ok",
			"message": "Server is running",
		})
	})

	// API v1 routes
	v1 := router.Group("/api/v1")
	{
		SetupAuthRoutes(v1)
		SetupUserRoutes(v1)
		SetupBrandRoutes(v1)
		SetupProductRoutes(v1)
		SetupShopRoutes(v1)
		SetupShopProductRoutes(v1)
		SetupInventoryRoutes(v1)
		SetupAuditLogRoutes(v1)
	}
}
