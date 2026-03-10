# 🏷️ Brands API - Complete Guide

## Overview

The Brands API provides complete CRUD operations for managing milk brands in the system.

---

## 📋 Endpoints

| Method | Endpoint | Description |
|--------|----------|-------------|
| GET | `/api/v1/brands` | Get all brands |
| GET | `/api/v1/brands?active=true` | Get active brands only |
| GET | `/api/v1/brands/:id` | Get brand by ID |
| POST | `/api/v1/brands` | Create new brand |
| PUT | `/api/v1/brands/:id` | Update brand |
| DELETE | `/api/v1/brands/:id` | Soft delete brand |
| DELETE | `/api/v1/brands/:id/hard` | Permanently delete brand |

---

## 🚀 API Examples

### 1️⃣ Create Brand

**Request:**
```bash
curl -X POST http://localhost:8080/api/v1/brands \
  -H "Content-Type: application/json" \
  -d '{
    "name": "Aavin",
    "description": "Tamil Nadu Cooperative Milk Producers Federation",
    "logo_url": "https://example.com/logos/aavin.png",
    "is_active": true,
    "created_by": 1
  }'
```

**Response (201 Created):**
```json
{
  "success": true,
  "message": "Brand created successfully",
  "data": {
    "id": 1,
    "name": "Aavin",
    "description": "Tamil Nadu Cooperative Milk Producers' Federation",
    "logo_url": "https://example.com/logos/aavin.png",
    "is_active": true,
    "created_at": "2026-03-06T10:30:00+05:30",
    "updated_at": "2026-03-06T10:30:00+05:30",
    "created_by": 1
  }
}
```

---

### 2️⃣ Get All Brands

**Request:**
```bash
curl -X GET http://localhost:8080/api/v1/brands
```

**Response (200 OK):**
```json
{
  "success": true,
  "message": "Brands retrieved successfully",
  "data": [
    {
      "id": 1,
      "name": "Aavin",
      "description": "Tamil Nadu Cooperative Milk Producers' Federation",
      "logo_url": "https://example.com/logos/aavin.png",
      "is_active": true,
      "created_at": "2026-03-06T10:30:00+05:30",
      "updated_at": "2026-03-06T10:30:00+05:30"
    },
    {
      "id": 2,
      "name": "Amul",
      "description": "Gujarat Cooperative Milk Marketing Federation",
      "logo_url": "https://example.com/logos/amul.png",
      "is_active": true,
      "created_at": "2026-03-06T10:31:00+05:30",
      "updated_at": "2026-03-06T10:31:00+05:30"
    }
  ]
}
```

---

### 3️⃣ Get Active Brands Only

**Request:**
```bash
curl -X GET "http://localhost:8080/api/v1/brands?active=true"
```

**Response:** Returns only brands where `is_active = true`

---

### 4️⃣ Get Brand by ID

**Request:**
```bash
curl -X GET http://localhost:8080/api/v1/brands/1
```

**Response (200 OK):**
```json
{
  "success": true,
  "message": "Brand retrieved successfully",
  "data": {
    "id": 1,
    "name": "Aavin",
    "description": "Tamil Nadu Cooperative Milk Producers' Federation",
    "logo_url": "https://example.com/logos/aavin.png",
    "is_active": true
  }
}
```

---

### 5️⃣ Update Brand

**Request:**
```bash
curl -X PUT http://localhost:8080/api/v1/brands/1 \
  -H "Content-Type: application/json" \
  -d '{
    "description": "Updated description",
    "logo_url": "https://example.com/logos/new-logo.png"
  }'
```

**Response (200 OK):**
```json
{
  "success": true,
  "message": "Brand updated successfully",
  "data": {
    "id": 1,
    "name": "Aavin",
    "description": "Updated description",
    "logo_url": "https://example.com/logos/new-logo.png",
    "is_active": true
  }
}
```

---

### 6️⃣ Soft Delete Brand

**Request:**
```bash
curl -X DELETE http://localhost:8080/api/v1/brands/1
```

**Response (200 OK):**
```json
{
  "success": true,
  "message": "Brand deleted successfully",
  "data": null
}
```

**Note:** This sets `is_active = false`. The brand still exists in the database.

---

### 7️⃣ Hard Delete Brand (Permanent)

**Request:**
```bash
curl -X DELETE http://localhost:8080/api/v1/brands/1/hard
```

**Response (200 OK):**
```json
{
  "success": true,
  "message": "Brand permanently deleted",
  "data": null
}
```

**⚠️ Warning:** This permanently removes the brand from the database!

---

## 📝 Required Fields

When creating a brand:
- ✅ `name` (required, min 2 characters, unique)

Optional fields:
- ⚪ `description`
- ⚪ `logo_url`
- ⚪ `is_active` (default: true)
- ⚪ `created_by`

---

## 🧪 Testing

### Run All Tests:
```bash
chmod +x mocks/brands/test-brands.sh
./mocks/brands/test-brands.sh
```

### Individual Tests:

**Create Aavin:**
```bash
curl -X POST http://localhost:8080/api/v1/brands \
  -H "Content-Type: application/json" \
  -d @mocks/brands/create-brand-aavin.json
```

**Create Amul:**
```bash
curl -X POST http://localhost:8080/api/v1/brands \
  -H "Content-Type: application/json" \
  -d @mocks/brands/create-brand-amul.json
```

**Get All:**
```bash
curl -X GET http://localhost:8080/api/v1/brands
```

---

## ✅ Features

- ✅ **CRUD Operations** - Create, Read, Update, Delete
- ✅ **Soft Delete** - Deactivate brands without removing data
- ✅ **Hard Delete** - Permanently remove brands
- ✅ **Active Filter** - Get only active brands
- ✅ **Unique Names** - Prevents duplicate brand names
- ✅ **Validation** - Name length, uniqueness checks
- ✅ **Timestamps** - Auto-managed created_at and updated_at

---

## 🔍 Error Responses

**Brand Not Found (404):**
```json
{
  "success": false,
  "message": "Brand not found",
  "error": "brand not found"
}
```

**Duplicate Name (400):**
```json
{
  "success": false,
  "message": "Failed to create brand",
  "error": "brand with this name already exists"
}
```

**Invalid Name (400):**
```json
{
  "success": false,
  "message": "Failed to create brand",
  "error": "brand name must be at least 2 characters"
}
```

---

## 📚 Files

- `models/brand.go` - Brand model
- `database/brand_repository.go` - Database operations
- `services/brand_service.go` - Business logic
- `controllers/brand_controller.go` - HTTP handlers
- `routes/brand_routes.go` - Route definitions
- `mocks/brands/*.json` - Test data
- `mocks/brands/test-brands.sh` - Automated tests

---

**Happy Testing! 🎉**

