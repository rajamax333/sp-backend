# 🚀 Brands API - Quick Reference

## Base URL
```
http://localhost:8080/api/v1/brands
```

---

## 📋 All Endpoints

```bash
# 1. Get all brands
curl -X GET http://localhost:8080/api/v1/brands

# 2. Get active brands only
curl -X GET "http://localhost:8080/api/v1/brands?active=true"

# 3. Get brand by ID
curl -X GET http://localhost:8080/api/v1/brands/1

# 4. Create brand
curl -X POST http://localhost:8080/api/v1/brands \
  -H "Content-Type: application/json" \
  -d '{
    "name": "Aavin",
    "description": "Tamil Nadu Cooperative Milk Producers Federation",
    "logo_url": "https://example.com/logos/aavin.png",
    "is_active": true
  }'

# 5. Update brand
curl -X PUT http://localhost:8080/api/v1/brands/1 \
  -H "Content-Type: application/json" \
  -d '{
    "description": "Updated description",
    "logo_url": "https://example.com/logos/new-logo.png"
  }'

# 6. Soft delete (deactivate)
curl -X DELETE http://localhost:8080/api/v1/brands/1

# 7. Hard delete (permanent)
curl -X DELETE http://localhost:8080/api/v1/brands/1/hard
```

---

## 📝 Required Fields

**Create:**
- ✅ `name` (required, min 2 chars, unique)

**Optional:**
- ⚪ `description`
- ⚪ `logo_url`
- ⚪ `is_active` (default: true)
- ⚪ `created_by`

---

## 🧪 Quick Test

```bash
# Run all tests
chmod +x mocks/brands/test-brands.sh
./mocks/brands/test-brands.sh

# Or use mock files
curl -X POST http://localhost:8080/api/v1/brands \
  -H "Content-Type: application/json" \
  -d @mocks/brands/create-brand-aavin.json
```

---

## ✅ Success Response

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
    "updated_at": "2026-03-06T10:30:00+05:30"
  }
}
```

---

## ❌ Error Responses

**Duplicate Name:**
```json
{
  "success": false,
  "message": "Failed to create brand",
  "error": "brand with this name already exists"
}
```

**Not Found:**
```json
{
  "success": false,
  "message": "Brand not found",
  "error": "brand not found"
}
```

---

## 🔄 Setup Steps

1. **Create table:**
   ```bash
   mysql -u root -p sp_accounts_sales < database/migrations/create_brands_table.sql
   ```

2. **Restart server:**
   ```bash
   go run main.go
   ```

3. **Test:**
   ```bash
   ./mocks/brands/test-brands.sh
   ```

---

**Done! 🎉**

