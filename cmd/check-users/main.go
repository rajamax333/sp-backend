package main

import (
	"log"
	"sp-shop-be/config"
	"sp-shop-be/database"
	"sp-shop-be/models"
)

func main() {
	log.Println("=== User Database Check Tool ===")
	log.Println("")

	// Load configuration
	config.LoadConfig()

	// Connect to database
	database.Connect()

	if database.DB == nil {
		log.Fatal("Failed to connect to database")
	}

	log.Println("Connected to database successfully!")
	log.Println("")

	// Fetch all users
	var users []models.User
	result := database.DB.Find(&users)

	if result.Error != nil {
		log.Fatal("Failed to fetch users:", result.Error)
	}

	if len(users) == 0 {
		log.Println("No users found in database.")
		return
	}

	log.Printf("Found %d user(s):\n", len(users))
	log.Println("")

	// Display users with password hash
	for i, user := range users {
		log.Printf("User #%d:\n", i+1)
		log.Printf("  ID:            %d\n", user.ID)
		log.Printf("  Name:          %s\n", user.Name)
		log.Printf("  Email:         %s\n", user.Email)
		log.Printf("  Role:          %s\n", user.Role)
		log.Printf("  IsActive:      %t\n", user.IsActive)
		log.Printf("  PasswordHash:  %s\n", user.PasswordHash)
		if user.PasswordHash == "" {
			log.Printf("  ⚠️  WARNING: Password hash is EMPTY!\n")
		} else {
			log.Printf("  ✅ Password hash exists (length: %d)\n", len(user.PasswordHash))
		}
		log.Printf("  CreatedAt:     %s\n", user.CreatedAt)
		if user.LastLogin != nil {
			log.Printf("  LastLogin:     %s\n", *user.LastLogin)
		} else {
			log.Printf("  LastLogin:     Never\n")
		}
		log.Println("")
	}

	log.Println("=== Check Complete ===")
}
