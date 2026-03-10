# 🤖 Product Name Auto-Generation

## Overview

The backend automatically generates the `product_name` field by combining `brand` and `category` when creating or updating products. This means **you don't need to provide `product_name` in your API requests** - it will be generated automatically!

---

## How It Works

### Formula:
```
product_name = brand + " " + category_full_name
```

Where:
- **FCM** → "Full Cream Milk"
- **SM** → "Standardized Milk"

### Examples:
| Brand | Category | Auto-Generated Product Name |
|-------|----------|----------------------------|
| Aavin | FCM | `Aavin Full Cream Milk` |
| Aavin | SM | `Aavin Standardized Milk` |
| Amul | FCM | `Amul Full Cream Milk` |
| Nandini | SM | `Nandini Standardized Milk` |

---

## Creating Products

### ✅ Without product_name (Recommended)

**Request:**
```bash
curl -X POST http://localhost:8080/api/v1/products \
  -H "Content-Type: application/json" \
  -d '{
    "brand": "Aavin",
    "category": "FCM",
    "type": "500ml",
    "price": 28.50,
    "in_stock": true
  }'
```

**Response:**
```json
{
  "success": true,
  "message": "Product created successfully",
  "data": {
    "id": 1,
    "product_name": "Aavin Full Cream Milk",  ← Auto-generated!
    "brand": "Aavin",
    "category": "FCM",
    "type": "500ml",
    "price": 28.50,
    "in_stock": true
  }
}
```

### ✅ With custom product_name (Optional)

If you want a custom name, you can still provide it:

**Request:**
```bash
curl -X POST http://localhost:8080/api/v1/products \
  -H "Content-Type: application/json" \
  -d '{
    "product_name": "Aavin Premium Full Cream Milk",
    "brand": "Aavin",
    "category": "FCM",
    "type": "500ml",
    "price": 28.50
  }'
```

**Response:**
```json
{
  "success": true,
  "data": {
    "product_name": "Aavin Premium Full Cream Milk",  ← Your custom name
    "brand": "Aavin",
    "category": "FCM"
  }
}
```

---

## Updating Products

### Auto-generation on Update

When you update `brand` or `category`, the `product_name` is automatically regenerated:

**Request:**
```bash
curl -X PUT http://localhost:8080/api/v1/products/1 \
  -H "Content-Type: application/json" \
  -d '{
    "brand": "Nandini",
    "category": "SM"
  }'
```

**Response:**
```json
{
  "success": true,
  "message": "Product updated successfully",
  "data": {
    "id": 1,
    "product_name": "Nandini Standardized Milk",  ← Auto-updated!
    "brand": "Nandini",
    "category": "SM"
  }
}
```

### Prevent Auto-generation on Update

If you want to keep a custom name when updating brand/category, explicitly provide `product_name`:

**Request:**
```bash
curl -X PUT http://localhost:8080/api/v1/products/1 \
  -H "Content-Type: application/json" \
  -d '{
    "brand": "Nandini",
    "category": "SM",
    "product_name": "Nandini Special Milk"
  }'
```

---

## Required Fields

When creating a product, you **must** provide:
- ✅ `brand` (required)
- ✅ `category` (required - either "FCM" or "SM")
- ✅ `type` (required - one of: "100ml", "200ml", "500ml", "1L", "2L")
- ✅ `price` (required - must be > 0)

Optional fields:
- ⚪ `product_name` (auto-generated if not provided)
- ⚪ `description`
- ⚪ `image_url`
- ⚪ `in_stock` (default: true)
- ⚪ `created_by`

---

## Examples

### Example 1: Create Aavin FCM 500ml
```bash
curl -X POST http://localhost:8080/api/v1/products \
  -H "Content-Type: application/json" \
  -d '{
    "brand": "Aavin",
    "category": "FCM",
    "type": "500ml",
    "price": 28.50
  }'
```
**Result:** `product_name = "Aavin Full Cream Milk"`

### Example 2: Create Amul SM 1L
```bash
curl -X POST http://localhost:8080/api/v1/products \
  -H "Content-Type: application/json" \
  -d '{
    "brand": "Amul",
    "category": "SM",
    "type": "1L",
    "price": 52.00
  }'
```
**Result:** `product_name = "Amul Standardized Milk"`

### Example 3: Update brand only
```bash
curl -X PUT http://localhost:8080/api/v1/products/1 \
  -H "Content-Type: application/json" \
  -d '{
    "brand": "Nandini"
  }'
```
**Result:** `product_name = "Nandini Full Cream Milk"` (category stays FCM)

---

## Important Notes

⚠️ **Server Restart Required**

After updating the code, you **MUST restart the server** for changes to take effect:

```bash
# Stop the server (Ctrl+C)
# Then restart:
go run main.go
```

✅ **Backward Compatible**

This feature is backward compatible:
- Old code that sends `product_name` will still work
- New code can omit `product_name` and it will be auto-generated

---

## Testing

Use the updated mock files:

```bash
# Test auto-generation
curl -X POST http://localhost:8080/api/v1/products \
  -H "Content-Type: application/json" \
  -d @mocks/products/create-product-fcm.json

# Test update with auto-generation
curl -X PUT http://localhost:8080/api/v1/products/1 \
  -H "Content-Type: application/json" \
  -d @mocks/products/update-brand-category.json
```

---

## Summary

✅ **Benefits:**
- Less typing - no need to manually create product names
- Consistency - all product names follow the same format
- Flexibility - can still provide custom names if needed
- Auto-update - names update when brand/category changes

🎯 **Best Practice:**
- Omit `product_name` when creating products
- Let the backend generate it automatically
- Only provide `product_name` if you need a custom name

