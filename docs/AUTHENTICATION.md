# Authentication System Documentation

## Overview

The authentication system provides secure user login functionality with password hashing and comprehensive error handling.

## Features

- ✅ Email and password-based authentication
- ✅ Secure password hashing using bcrypt
- ✅ Account status validation (active/inactive)
- ✅ Last login timestamp tracking
- ✅ Comprehensive error handling
- ✅ Input validation

## API Endpoint

### Login

**Endpoint:** `POST /api/v1/auth/login`

**Request Body:**
```json
{
  "email": "user@example.com",
  "password": "your-password"
}
```

**Success Response (200 OK):**
```json
{
  "success": true,
  "message": "Login successful",
  "data": {
    "id": 1,
    "name": "John Doe",
    "email": "user@example.com",
    "role": "user",
    "created_at": "2024-01-01T00:00:00Z",
    "updated_at": "2024-01-01T00:00:00Z",
    "last_login": "2024-01-01T12:00:00Z",
    "is_active": true
  }
}
```

**Error Responses:**

1. **Invalid Request Body (400 Bad Request):**
```json
{
  "success": false,
  "message": "Invalid request body",
  "error": "validation error details"
}
```

2. **Empty Credentials (401 Unauthorized):**
```json
{
  "success": false,
  "message": "Authentication failed",
  "error": "email is required"
}
```
or
```json
{
  "success": false,
  "message": "Authentication failed",
  "error": "password is required"
}
```

3. **Invalid Credentials (401 Unauthorized):**
```json
{
  "success": false,
  "message": "Authentication failed",
  "error": "invalid email or password"
}
```

4. **Inactive Account (401 Unauthorized):**
```json
{
  "success": false,
  "message": "Authentication failed",
  "error": "account is inactive or locked"
}
```

## Security Features

### Password Hashing
- Uses bcrypt algorithm with default cost (10)
- Passwords are never stored in plain text
- Password hash is excluded from JSON responses (via `json:"-"` tag)

### Error Messages
- Generic error messages for invalid credentials to prevent user enumeration
- Specific errors only for validation issues (empty fields)

### Account Protection
- Checks account active status before authentication
- Prevents login to inactive or locked accounts

## Usage Example

### Using cURL:
```bash
curl -X POST http://localhost:8080/api/v1/auth/login \
  -H "Content-Type: application/json" \
  -d '{
    "email": "user@example.com",
    "password": "your-password"
  }'
```

### Using JavaScript (fetch):
```javascript
const response = await fetch('http://localhost:8080/api/v1/auth/login', {
  method: 'POST',
  headers: {
    'Content-Type': 'application/json',
  },
  body: JSON.stringify({
    email: 'user@example.com',
    password: 'your-password'
  })
});

const data = await response.json();
console.log(data);
```

## Implementation Details

### Components

1. **Password Utility (`utils/password.go`)**
   - `HashPassword(password string)` - Hashes passwords using bcrypt
   - `ComparePassword(hashedPassword, password string)` - Verifies passwords

2. **Auth Service (`services/auth_service.go`)**
   - `Login(email, password string)` - Main authentication logic
   - Validates input, checks credentials, updates last login

3. **Auth Controller (`controllers/auth_controller.go`)**
   - `Login(c *gin.Context)` - HTTP handler for login endpoint

4. **Auth Routes (`routes/auth_routes.go`)**
   - Defines authentication endpoints

## Testing

Run the authentication tests:
```bash
go test ./services -v -run TestLogin
```

## Future Enhancements

- [ ] JWT token generation
- [ ] Refresh token support
- [ ] Password reset functionality
- [ ] Two-factor authentication (2FA)
- [ ] Rate limiting for login attempts
- [ ] Account lockout after failed attempts
- [ ] Session management

