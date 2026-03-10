# 🚀 QUICK FIX - Run This Now!

## Problem
```
Error 1364 (HY000): Field 'password' doesn't have a default value
```

Your database has `password` column but the code expects `password_hash`.

---

## ⚡ FASTEST FIX (Run this command)

```bash
go run cmd/fix-password-column/main.go
```

This tool will:
1. ✅ Check your database schema
2. ✅ Automatically rename `password` to `password_hash`
3. ✅ Verify the change
4. ✅ Tell you if it worked

---

## If the above doesn't work, try this:

### Option 1: Direct SQL
```bash
mysql -u root sp_accounts_sales -e "ALTER TABLE users CHANGE COLUMN password password_hash VARCHAR(255) NOT NULL;"
```

### Option 2: Interactive MySQL
```bash
mysql -u root sp_accounts_sales
```

Then run:
```sql
ALTER TABLE users CHANGE COLUMN password password_hash VARCHAR(255) NOT NULL;
EXIT;
```

---

## ✅ Test After Fix

```bash
curl -X POST http://localhost:8080/api/v1/users \
  -H "Content-Type: application/json" \
  -d '{
    "name": "Test User",
    "email": "test@example.com",
    "password": "password123"
  }'
```

You should get:
```json
{
  "success": true,
  "message": "User created successfully",
  "data": {
    "id": 1,
    "name": "Test User",
    "email": "test@example.com",
    "role": "user",
    "is_active": true
  }
}
```

---

## 🎯 What Changed in the Code

I've already updated your code to:
- ✅ Accept `password` in JSON requests
- ✅ Automatically hash passwords using bcrypt
- ✅ Store hashed passwords in `password_hash` column
- ✅ Never return passwords in API responses
- ✅ Validate password length (minimum 6 characters)

All you need to do is fix the database schema!

