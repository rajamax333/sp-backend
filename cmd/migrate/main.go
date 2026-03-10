package main

import (
	"log"
	"sp-shop-be/config"
	"sp-shop-be/database"
	"sp-shop-be/models"
)

func main() {
	log.Println("=== Database Migration Tool ===")

	// Load configuration
	log.Println("Loading configuration...")
	config.LoadConfig()

	// Connect to database
	log.Println("Connecting to database...")
	database.Connect()

	if database.DB == nil {
		log.Fatal("Failed to connect to database")
	}

	log.Println("Connected successfully!")
	log.Println("")
	log.Println("Starting migration...")
	log.Println("This will update the database schema to match the models.")
	log.Println("")

	// Auto-migrate all models
	err := database.DB.AutoMigrate(
		&models.User{},
		&models.Brand{},
		&models.Product{},
		&models.Shop{},
		&models.ShopProduct{},
		&models.Inventory{},
		&models.AuditLog{},
	)

	if err != nil {
		log.Fatal("Migration failed:", err)
	}

	log.Println("")
	log.Println("✅ Migration completed successfully!")
	log.Println("")
	log.Println("Database schema has been updated to match the models.")
	log.Println("Note: GORM AutoMigrate only adds missing columns and indexes.")
	log.Println("It does NOT rename or delete existing columns.")
	log.Println("")
	log.Println("If you have a 'password' column, you still need to rename it manually:")
	log.Println("  ALTER TABLE users CHANGE COLUMN password password_hash VARCHAR(255) NOT NULL;")
}
