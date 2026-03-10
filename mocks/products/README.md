# 🥛 Products API - Complete Guide

Complete curl requests and responses for all product endpoints.

---

## 📋 Table of Contents

1. [Create Product](#1-create-product)
2. [Get All Products](#2-get-all-products)
3. [Get Products by Brand](#3-get-products-by-brand)
4. [Get Products by Category](#4-get-products-by-category)
5. [Get Product by ID](#5-get-product-by-id)
6. [Update Product](#6-update-product)
7. [Delete Product](#7-delete-product)

---

## Product Model

```json
{
  "id": 1,
  "product_name": "Aavin Full Cream Milk",
  "brand": "Aavin",
  "category": "FCM",
  "type": "500ml",
  "description": "Fresh full cream milk from Aavin",
  "price": 28.50,
  "image_url": "https://example.com/images/aavin-fcm-500ml.jpg",
  "in_stock": true,
  "created_at": "2026-02-28T12:00:00Z",
  "updated_at": "2026-02-28T12:00:00Z",
  "created_by": 1
}
```

### Field Constraints:
- **category**: `FCM` (Full Cream Milk) or `SM` (Standardized Milk)
- **type**: `100ml`, `200ml`, `500ml`, `1L`, `2L`
- **price**: Decimal (10,2)
- **in_stock**: Boolean (default: true)

---

## 1. Create Product

### Request:
```bash
curl -X POST http://localhost:8080/api/v1/products \
  -H "Content-Type: application/json" \
  -d '{
    "product_name": "Aavin Full Cream Milk",
    "brand": "Aavin",
    "category": "FCM",
    "type": "500ml",
    "description": "Fresh full cream milk from Aavin",
    "price": 28.50,
    "image_url": "https://example.com/images/aavin-fcm-500ml.jpg",
    "in_stock": true,
    "created_by": 1
  }'
```

### Success Response (201 Created):
```json
{
  "success": true,
  "message": "Product created successfully",
  "data": {
    "id": 1,
    "product_name": "Aavin Full Cream Milk",
    "brand": "Aavin",
    "category": "FCM",
    "type": "500ml",
    "description": "Fresh full cream milk from Aavin",
    "price": 28.50,
    "image_url": "https://example.com/images/aavin-fcm-500ml.jpg",
    "in_stock": true,
    "created_at": "2026-02-28T12:00:00.123+05:30",
    "updated_at": "2026-02-28T12:00:00.123+05:30",
    "created_by": 1
  }
}
```

### Error Response (400 Bad Request):
```json
{
  "success": false,
  "message": "Invalid request body",
  "error": "Key: 'Product.ProductName' Error:Field validation for 'ProductName' failed on the 'required' tag"
}
```

---

## 2. Get All Products

### Request:
```bash
curl -X GET http://localhost:8080/api/v1/products
```

### Success Response (200 OK):
```json
{
  "success": true,
  "message": "Products retrieved successfully",
  "data": [
    {
      "id": 1,
      "product_name": "Aavin Full Cream Milk",
      "brand": "Aavin",
      "category": "FCM",
      "type": "500ml",
      "description": "Fresh full cream milk from Aavin",
      "price": 28.50,
      "image_url": "https://example.com/images/aavin-fcm-500ml.jpg",
      "in_stock": true,
      "created_at": "2026-02-28T12:00:00.123+05:30",
      "updated_at": "2026-02-28T12:00:00.123+05:30",
      "created_by": 1
    },
    {
      "id": 2,
      "product_name": "Aavin Standardized Milk",
      "brand": "Aavin",
      "category": "SM",
      "type": "1L",
      "description": "Fresh standardized milk from Aavin",
      "price": 48.00,
      "image_url": "https://example.com/images/aavin-sm-1l.jpg",
      "in_stock": true,
      "created_at": "2026-02-28T12:05:00.456+05:30",
      "updated_at": "2026-02-28T12:05:00.456+05:30",
      "created_by": 1
    }
  ]
}
```

---

## 3. Get Products by Brand

### Request:
```bash
curl -X GET "http://localhost:8080/api/v1/products?brand=Aavin"
```

### Success Response (200 OK):
```json
{
  "success": true,
  "message": "Products retrieved successfully",
  "data": [
    {
      "id": 1,
      "product_name": "Aavin Full Cream Milk",
      "brand": "Aavin",
      "category": "FCM",
      "type": "500ml",
      "price": 28.50,
      "in_stock": true,
      "created_at": "2026-02-28T12:00:00.123+05:30",
      "updated_at": "2026-02-28T12:00:00.123+05:30"
    }
  ]
}
```

---

## 4. Get Products by Category

### Request:
```bash
curl -X GET "http://localhost:8080/api/v1/products?category=FCM"
```

### Success Response (200 OK):
```json
{
  "success": true,
  "message": "Products retrieved successfully",
  "data": [
    {
      "id": 1,
      "product_name": "Aavin Full Cream Milk",
      "brand": "Aavin",
      "category": "FCM",
      "type": "500ml",
      "price": 28.50,
      "in_stock": true
    }
  ]
}
```

---

## 5. Get Product by ID

### Request:
```bash
curl -X GET http://localhost:8080/api/v1/products/1
```

### Success Response (200 OK):
```json
{
  "success": true,
  "message": "Product retrieved successfully",
  "data": {
    "id": 1,
    "product_name": "Aavin Full Cream Milk",
    "brand": "Aavin",
    "category": "FCM",
    "type": "500ml",
    "description": "Fresh full cream milk from Aavin",
    "price": 28.50,
    "image_url": "https://example.com/images/aavin-fcm-500ml.jpg",
    "in_stock": true,
    "created_at": "2026-02-28T12:00:00.123+05:30",
    "updated_at": "2026-02-28T12:00:00.123+05:30",
    "created_by": 1
  }
}
```

### Error Response (404 Not Found):
```json
{
  "success": false,
  "message": "Product not found",
  "error": "product not found"
}
```

---

## 6. Update Product

### Request (Partial Update):
```bash
curl -X PUT http://localhost:8080/api/v1/products/1 \
  -H "Content-Type: application/json" \
  -d '{
    "price": 30.00,
    "in_stock": false
  }'
```

### Success Response (200 OK):
```json
{
  "success": true,
  "message": "Product updated successfully",
  "data": {
    "id": 1,
    "product_name": "Aavin Full Cream Milk",
    "brand": "Aavin",
    "category": "FCM",
    "type": "500ml",
    "description": "Fresh full cream milk from Aavin",
    "price": 30.00,
    "image_url": "https://example.com/images/aavin-fcm-500ml.jpg",
    "in_stock": false,
    "created_at": "2026-02-28T12:00:00.123+05:30",
    "updated_at": "2026-02-28T13:30:00.789+05:30",
    "created_by": 1
  }
}
```

---

## 7. Delete Product

### Request:
```bash
curl -X DELETE http://localhost:8080/api/v1/products/1
```

### Success Response (200 OK):
```json
{
  "success": true,
  "message": "Product deleted successfully",
  "data": null
}
```

### Error Response (404 Not Found):
```json
{
  "success": false,
  "message": "Failed to delete product",
  "error": "product not found"
}
```

---

## 📝 Quick Reference

| Method | Endpoint | Description |
|--------|----------|-------------|
| POST | `/api/v1/products` | Create new product |
| GET | `/api/v1/products` | Get all products |
| GET | `/api/v1/products?brand=X` | Filter by brand |
| GET | `/api/v1/products?category=Y` | Filter by category |
| GET | `/api/v1/products/:id` | Get product by ID |
| PUT | `/api/v1/products/:id` | Update product |
| DELETE | `/api/v1/products/:id` | Delete product |

---

See `create-products.json`, `update-product.json`, and `test-products.sh` for ready-to-use examples!

