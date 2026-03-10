package main

import (
	"fmt"
	"log"
	"sp-shop-be/config"
	"sp-shop-be/database"
	"sp-shop-be/models"
	"sp-shop-be/routes"

	"github.com/gin-gonic/gin"
)

func main() {
	// Load configuration
	config.LoadConfig()

	// Connect to database
	database.Connect()

	// Run migrations
	database.Migrate(
		&models.User{},
		&models.Product{},
		&models.Shop{},
		&models.ShopProduct{},
		&models.Inventory{},
		&models.AuditLog{},
	)

	// Set Gin mode based on environment
	if config.AppConfig.Server.Env == "production" {
		gin.SetMode(gin.ReleaseMode)
	}

	// Initialize Gin router
	router := gin.Default()

	// Setup routes
	routes.SetupRoutes(router)

	// Start server
	port := config.AppConfig.Server.Port
	log.Printf("Server starting on port %s...", port)
	if err := router.Run(fmt.Sprintf(":%s", port)); err != nil {
		log.Fatal("Failed to start server:", err)
	}
}
