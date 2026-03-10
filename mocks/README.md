# API Mocks - Signup & Login Testing

This directory contains mock data and scripts for testing the authentication endpoints.

## 📁 Files

- `signup.json` - Mock data for creating a regular user
- `signup-admin.json` - Mock data for creating an admin user
- `login.json` - Mock data for successful login
- `login-wrong-password.json` - Mock data for failed login (wrong password)
- `test-api.sh` - Automated test script for all endpoints
- `README.md` - This file

---

## 🚀 Quick Start

### Method 1: Run All Tests Automatically

```bash
# Make the script executable
chmod +x mocks/test-api.sh

# Run all tests
./mocks/test-api.sh
```

### Method 2: Manual Testing with curl

**Signup (Create User):**
```bash
curl -X POST http://localhost:8080/api/v1/users \
  -H "Content-Type: application/json" \
  -d @mocks/signup.json
```

**Login:**
```bash
curl -X POST http://localhost:8080/api/v1/auth/login \
  -H "Content-Type: application/json" \
  -d @mocks/login.json
```

**Create Admin User:**
```bash
curl -X POST http://localhost:8080/api/v1/users \
  -H "Content-Type: application/json" \
  -d @mocks/signup-admin.json
```

---

## 📋 API Endpoints

### 1. Signup (Create User)
- **Endpoint:** `POST /api/v1/users`
- **Mock File:** `signup.json` or `signup-admin.json`
- **Success Response:** 201 Created
- **Error Response:** 400 Bad Request (email exists, validation failed)

### 2. Login
- **Endpoint:** `POST /api/v1/auth/login`
- **Mock File:** `login.json`
- **Success Response:** 200 OK
- **Error Response:** 401 Unauthorized (invalid credentials, inactive account)

---

## ✅ Expected Responses

### Signup Success (201)
```json
{
  "success": true,
  "message": "User created successfully",
  "data": {
    "id": 1,
    "name": "John Doe",
    "email": "john@example.com",
    "role": "user",
    "is_active": true,
    "created_at": "2026-02-28T...",
    "updated_at": "2026-02-28T..."
  }
}
```

### Login Success (200)
```json
{
  "success": true,
  "message": "Login successful",
  "data": {
    "user": {
      "id": 1,
      "name": "John Doe",
      "email": "john@example.com",
      "role": "user",
      "is_active": true,
      "last_login": "2026-02-28T..."
    }
  }
}
```

### Login Failed (401)
```json
{
  "success": false,
  "message": "Authentication failed",
  "error": "invalid email or password"
}
```

---

## 🔍 Verify Password Hashes

After creating users, verify password hashes are stored:

```bash
go run cmd/check-users/main.go
```

---

## 🧪 Test Scenarios

The `test-api.sh` script runs these tests:

1. ✅ Create regular user (should succeed)
2. ✅ Create admin user (should succeed)
3. ✅ Login with correct password (should succeed)
4. ❌ Login with wrong password (should fail)
5. ❌ Duplicate signup (should fail - email exists)

---

## 📝 Customizing Mocks

Edit the JSON files to test different scenarios:

**Example: Test weak password**
```json
{
  "name": "Test User",
  "email": "test@example.com",
  "password": "123"
}
```
This should fail with validation error (min 6 characters).

**Example: Test missing fields**
```json
{
  "email": "test@example.com"
}
```
This should fail with required field validation error.

---

## 🛠️ Prerequisites

- Server running on `http://localhost:8080`
- `jq` installed for pretty JSON output (optional)
  ```bash
  # Install jq on macOS
  brew install jq
  
  # Install jq on Ubuntu/Debian
  sudo apt-get install jq
  ```

---

## 📞 Support

If tests fail, check:
1. Is the server running? `go run main.go`
2. Is the database connected?
3. Has the password column been fixed? `go run cmd/fix-password-column/main.go`

