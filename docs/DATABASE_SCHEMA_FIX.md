# Database Schema Fix Guide

## Problem
The error `Field 'password' doesn't have a default value` indicates a mismatch between your Go model and the database schema.

**Go Model expects:** `password_hash` column  
**Database has:** `password` column

## Solution Options

### Option 1: Fix the Database Schema (Recommended)

Run this SQL command to rename the column:

```sql
ALTER TABLE users 
CHANGE COLUMN password password_hash VARCHAR(255) NOT NULL;
```

**How to run:**
```bash
mysql -u root -p sp_accounts_sales < database/migrations/fix_user_password_column.sql
```

Or manually:
```bash
mysql -u root -p sp_accounts_sales
```
Then paste the ALTER TABLE command.

---

### Option 2: Update the Go Model (Not Recommended)

If you want to keep the database column as `password`, update the model:

**File:** `models/user.go`

Change line 10 from:
```go
PasswordHash string `gorm:"type:varchar(255);not null;column:password_hash" json:"-"`
```

To:
```go
PasswordHash string `gorm:"type:varchar(255);not null;column:password" json:"-"`
```

---

### Option 3: Use GORM Auto-Migration

Let GORM automatically fix the schema:

**Create a migration script:** `database/migrate.go`

```go
package main

import (
	"log"
	"sp-shop-be/config"
	"sp-shop-be/database"
	"sp-shop-be/models"
)

func main() {
	// Load configuration
	config.LoadConfig()
	
	// Connect to database
	database.ConnectDB()
	
	// Auto-migrate the schema
	err := database.DB.AutoMigrate(
		&models.User{},
		&models.Product{},
		&models.Shop{},
		&models.ShopProduct{},
		&models.Inventory{},
		&models.AuditLog{},
	)
	
	if err != nil {
		log.Fatal("Migration failed:", err)
	}
	
	log.Println("Migration completed successfully!")
}
```

**Run migration:**
```bash
go run database/migrate.go
```

---

## Verification

After applying the fix, verify the schema:

```sql
DESCRIBE users;
```

You should see:
```
+---------------+--------------+------+-----+---------+----------------+
| Field         | Type         | Null | Key | Default | Extra          |
+---------------+--------------+------+-----+---------+----------------+
| id            | int unsigned | NO   | PRI | NULL    | auto_increment |
| name          | varchar(255) | NO   |     | NULL    |                |
| email         | varchar(255) | NO   | UNI | NULL    |                |
| password_hash | varchar(255) | NO   |     | NULL    |                |
| role          | enum(...)    | YES  | MUL | user    |                |
| created_at    | datetime(3)  | YES  |     | NULL    |                |
| updated_at    | datetime(3)  | YES  |     | NULL    |                |
| last_login    | datetime(3)  | YES  |     | NULL    |                |
| is_active     | tinyint(1)   | YES  |     | 1       |                |
+---------------+--------------+------+-----+---------+----------------+
```

---

## Creating Users with Hashed Passwords

When creating users, always hash the password first:

```go
import (
	"sp-shop-be/models"
	"sp-shop-be/services"
	"sp-shop-be/utils"
)

// Hash the password
hashedPassword, err := utils.HashPassword("mypassword123")
if err != nil {
	// Handle error
}

// Create user
user := &models.User{
	Name:         "John Doe",
	Email:        "john@example.com",
	PasswordHash: hashedPassword,
	Role:         "user",
	IsActive:     true,
}

userService := services.NewUserService()
err = userService.CreateUser(user)
```

---

## Testing

After fixing the schema, test user creation:

```bash
curl -X POST http://localhost:8080/api/v1/users \
  -H "Content-Type: application/json" \
  -d '{
    "name": "Test User",
    "email": "test@example.com",
    "password": "testpassword123"
  }'
```

**Note:** You'll need to update your user controller to hash the password before creating the user.

