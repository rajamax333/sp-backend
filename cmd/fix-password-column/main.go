package main

import (
	"log"
	"sp-shop-be/config"
	"sp-shop-be/database"
)

func main() {
	log.Println("=== Fix Password Column Tool ===")
	log.Println("")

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

	// Check if password column exists
	log.Println("Checking current schema...")
	var columnExists bool
	err := database.DB.Raw(`
		SELECT COUNT(*) > 0 
		FROM information_schema.COLUMNS 
		WHERE TABLE_SCHEMA = DATABASE() 
		AND TABLE_NAME = 'users' 
		AND COLUMN_NAME = 'password'
	`).Scan(&columnExists).Error

	if err != nil {
		log.Fatal("Failed to check schema:", err)
	}

	if !columnExists {
		log.Println("✅ Column 'password' does not exist.")
		log.Println("Checking if 'password_hash' exists...")

		var passwordHashExists bool
		err := database.DB.Raw(`
			SELECT COUNT(*) > 0 
			FROM information_schema.COLUMNS 
			WHERE TABLE_SCHEMA = DATABASE() 
			AND TABLE_NAME = 'users' 
			AND COLUMN_NAME = 'password_hash'
		`).Scan(&passwordHashExists).Error

		if err != nil {
			log.Fatal("Failed to check schema:", err)
		}

		if passwordHashExists {
			log.Println("✅ Column 'password_hash' already exists!")
			log.Println("✅ Schema is correct. No changes needed.")
		} else {
			log.Println("⚠️  Neither 'password' nor 'password_hash' column exists.")
			log.Println("Run the migration tool to create the schema:")
			log.Println("  go run cmd/migrate/main.go")
		}
		return
	}

	log.Println("⚠️  Found 'password' column. It needs to be renamed to 'password_hash'.")
	log.Println("")
	log.Println("Attempting to rename column...")

	// Rename the column
	err = database.DB.Exec(`
		ALTER TABLE users 
		CHANGE COLUMN password password_hash VARCHAR(255) NOT NULL
	`).Error

	if err != nil {
		log.Println("")
		log.Println("❌ Failed to rename column automatically:", err)
		log.Println("")
		log.Println("Please run this SQL command manually:")
		log.Println("  ALTER TABLE users CHANGE COLUMN password password_hash VARCHAR(255) NOT NULL;")
		log.Println("")
		log.Println("You can run it using:")
		log.Println("  mysql -u root -p sp_accounts_sales -e \"ALTER TABLE users CHANGE COLUMN password password_hash VARCHAR(255) NOT NULL;\"")
		return
	}

	log.Println("")
	log.Println("✅ Successfully renamed 'password' to 'password_hash'!")
	log.Println("")

	// Verify the change
	log.Println("Verifying the change...")
	var newColumnExists bool
	err = database.DB.Raw(`
		SELECT COUNT(*) > 0 
		FROM information_schema.COLUMNS 
		WHERE TABLE_SCHEMA = DATABASE() 
		AND TABLE_NAME = 'users' 
		AND COLUMN_NAME = 'password_hash'
	`).Scan(&newColumnExists).Error

	if err != nil {
		log.Println("Warning: Could not verify the change:", err)
		return
	}

	if newColumnExists {
		log.Println("✅ Verification successful! Column 'password_hash' exists.")
		log.Println("")
		log.Println("🎉 Database schema is now correct!")
		log.Println("You can now create users successfully.")
	} else {
		log.Println("⚠️  Verification failed. Please check the database manually.")
	}
}

func init() {
	// Customize log format
	log.SetFlags(0)
}
