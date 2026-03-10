# 🔧 URGENT: Fix Database Schema

## The Problem
Your database has a `password` column, but the Go code expects `password_hash`.

## Quick Fix (Choose ONE method)

---

### Method 1: Using MySQL Command Line (Recommended)

**Step 1:** Open your terminal and connect to MySQL:
```bash
mysql -u root -p sp_accounts_sales
```
(Press Enter when asked for password if it's empty)

**Step 2:** Run this command:
```sql
ALTER TABLE users CHANGE COLUMN password password_hash VARCHAR(255) NOT NULL;
```

**Step 3:** Verify the change:
```sql
DESCRIBE users;
```

You should see `password_hash` instead of `password`.

**Step 4:** Exit MySQL:
```sql
EXIT;
```

---

### Method 2: Using SQL File

**Step 1:** Run this command in your terminal:
```bash
mysql -u root -p sp_accounts_sales < database/migrations/fix_user_password_column.sql
```
(Press Enter when asked for password if it's empty)

---

### Method 3: Using MySQL Workbench or phpMyAdmin

1. Open MySQL Workbench or phpMyAdmin
2. Connect to your database
3. Select the `sp_accounts_sales` database
4. Select the `users` table
5. Find the `password` column
6. Rename it to `password_hash`
7. Save changes

---

### Method 4: Using GORM Auto-Migration (Alternative)

If you want GORM to handle the schema, create this file:

**File:** `cmd/migrate/main.go`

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
	
	log.Println("Starting migration...")
	
	// Drop the old column and let GORM recreate it
	// WARNING: This will delete all existing passwords!
	database.DB.Migrator().DropColumn(&models.User{}, "password")
	
	// Auto-migrate to create password_hash column
	err := database.DB.AutoMigrate(&models.User{})
	if err != nil {
		log.Fatal("Migration failed:", err)
	}
	
	log.Println("Migration completed successfully!")
	log.Println("Note: All existing user passwords have been cleared.")
	log.Println("Users will need to reset their passwords.")
}
```

Then run:
```bash
go run cmd/migrate/main.go
```

**⚠️ WARNING:** This will delete all existing passwords!

---

## After Fixing

Test user creation:
```bash
curl -X POST http://localhost:8080/api/v1/users \
  -H "Content-Type: application/json" \
  -d '{
    "name": "Test User",
    "email": "test@example.com",
    "password": "testpass123"
  }'
```

You should get a success response!

---

## Verification

After running the fix, verify the schema:

```bash
mysql -u root -p sp_accounts_sales -e "DESCRIBE users;"
```

Expected output should include:
```
password_hash | varchar(255) | NO | | NULL |
```

NOT:
```
password | varchar(255) | NO | | NULL |
```

