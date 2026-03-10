# 🔄 Brand Migration Guide - From String to Foreign Key

## 📋 Overview

This guide will help you migrate your database from using `brand` as a string field to using `brand_id` as a foreign key relationship with a dedicated `brands` table.

---

## ⚠️ IMPORTANT: Read Before Starting

**This migration will:**
1. Create a `brands` table
2. Add `brand_id` column to `products` table
3. Migrate existing brand data
4. Remove the old `brand` string column

**Backup your database before proceeding!**

```bash
mysqldump -u root -p sp_accounts_sales > backup_before_brand_migration_$(date +%Y%m%d).sql
```

---

## 🚀 Migration Steps

### Step 1: Create Brands Table

Run the brands table migration:

```bash
mysql -u root -p sp_accounts_sales < database/migrations/create_brands_table.sql
```

**This creates:**
- `brands` table with columns: id, name, description, logo_url, is_active, created_at, updated_at, created_by
- Sample brands: Aavin, Amul, Nandini, Heritage, Mother Dairy

**Verify:**
```sql
SELECT * FROM brands;
```

Expected output:
```
+----+---------------+--------------------------------------------------+
| id | name          | description                                      |
+----+---------------+--------------------------------------------------+
|  1 | Aavin         | Tamil Nadu Cooperative Milk Producers' Federation|
|  2 | Amul          | Gujarat Cooperative Milk Marketing Federation    |
|  3 | Nandini       | Karnataka Milk Federation                        |
|  4 | Heritage      | Heritage Foods Limited                           |
|  5 | Mother Dairy  | Mother Dairy Fruit & Vegetable Pvt. Ltd.        |
+----+---------------+--------------------------------------------------+
```

---

### Step 2: Migrate Products Table

Run the products migration:

```bash
mysql -u root -p sp_accounts_sales < database/migrations/migrate_products_to_brand_id.sql
```

**This migration:**
1. ✅ Adds `brand_id` column to products
2. ✅ Maps existing brand names to brand IDs
3. ✅ Creates any missing brands automatically
4. ✅ Sets `brand_id` as NOT NULL
5. ✅ Adds foreign key constraint
6. ✅ Drops old `brand` column

**Verify:**
```sql
DESC products;
```

You should see `brand_id` instead of `brand`:
```
+--------------+------------------+------+-----+---------+----------------+
| Field        | Type             | Null | Key | Default | Extra          |
+--------------+------------------+------+-----+---------+----------------+
| id           | int unsigned     | NO   | PRI | NULL    | auto_increment |
| product_name | varchar(255)     | NO   |     | NULL    |                |
| brand_id     | int unsigned     | NO   | MUL | NULL    |                |
| category     | enum('FCM','SM') | NO   | MUL | NULL    |                |
...
```

**Check data migration:**
```sql
SELECT p.id, p.product_name, p.brand_id, b.name as brand_name 
FROM products p 
INNER JOIN brands b ON p.brand_id = b.id;
```

---

### Step 3: Restart Backend Server

**Stop the current server:**
```bash
# Press Ctrl+C in the terminal where server is running
```

**Restart the server:**
```bash
go run main.go
```

---

## 🧪 Testing

### Test 1: Create Brand

```bash
curl -X POST http://localhost:8080/api/v1/brands \
  -H "Content-Type: application/json" \
  -d '{
    "name": "Test Brand",
    "description": "Test brand for migration",
    "is_active": true
  }'
```

**Expected Response:**
```json
{
  "success": true,
  "message": "Brand created successfully",
  "data": {
    "id": 6,
    "name": "Test Brand",
    "description": "Test brand for migration",
    "is_active": true
  }
}
```

---

### Test 2: Create Product with brand_id

```bash
curl -X POST http://localhost:8080/api/v1/products \
  -H "Content-Type: application/json" \
  -d '{
    "brand_id": 1,
    "category": "FCM",
    "type": "500ml",
    "price": 28.50
  }'
```

**Expected Response:**
```json
{
  "success": true,
  "message": "Product created successfully",
  "data": {
    "id": 1,
    "product_name": "Aavin Full Cream Milk",
    "brand_id": 1,
    "brand": {
      "id": 1,
      "name": "Aavin",
      "description": "Tamil Nadu Cooperative Milk Producers' Federation"
    },
    "category": "FCM",
    "type": "500ml",
    "price": 28.50
  }
}
```

---

### Test 3: Get Products (with Brand relationship)

```bash
curl -X GET http://localhost:8080/api/v1/products
```

**Expected:** Products now include full `brand` object instead of just a string.

---

### Test 4: Update Product brand_id

```bash
curl -X PUT http://localhost:8080/api/v1/products/1 \
  -H "Content-Type: application/json" \
  -d '{
    "brand_id": 2
  }'
```

**Expected:** Product name auto-updates to "Amul Full Cream Milk"

---

## 📝 What Changed

### Before Migration

**Product Model:**
```go
type Product struct {
    Brand string `json:"brand"`  // String field
}
```

**Create Product Request:**
```json
{
  "brand": "Aavin",
  "category": "FCM"
}
```

---

### After Migration

**Product Model:**
```go
type Product struct {
    BrandID uint  `json:"brand_id"`
    Brand   Brand `json:"brand,omitempty"`  // Relationship
}
```

**Create Product Request:**
```json
{
  "brand_id": 1,
  "category": "FCM"
}
```

**Response includes full brand:**
```json
{
  "brand_id": 1,
  "brand": {
    "id": 1,
    "name": "Aavin",
    "description": "..."
  }
}
```

---

## 🔧 Files Modified

### Backend Code:
1. ✅ `models/product.go` - Changed Brand from string to relationship
2. ✅ `database/product_repository.go` - Added Brand preloading
3. ✅ `services/product_service.go` - Added brand validation
4. ✅ `controllers/product_controller.go` - Updated to use brand_id
5. ✅ `cmd/migrate/main.go` - Added Brand to AutoMigrate

### Database:
6. ✅ `database/migrations/create_brands_table.sql` - Creates brands table
7. ✅ `database/migrations/migrate_products_to_brand_id.sql` - Migrates products

### Mock Data:
8. ✅ `mocks/products/create-product-fcm.json` - Updated to use brand_id
9. ✅ `mocks/products/create-product-sm.json` - Updated to use brand_id
10. ✅ `mocks/products/create-product-amul.json` - Updated to use brand_id

---

## ✅ Benefits

| Feature | Before | After |
|---------|--------|-------|
| Brand Data | Duplicated in every product | Centralized in brands table |
| Brand Info | Just name | Name, description, logo, status |
| Data Integrity | No validation | Foreign key constraint |
| Brand Management | Manual updates | CRUD API available |
| Typos | Possible | Prevented by FK |
| Queries | String matching | Indexed FK joins |

---

## 🔄 Rollback (If Needed)

If something goes wrong, restore from backup:

```bash
mysql -u root -p sp_accounts_sales < backup_before_brand_migration_YYYYMMDD.sql
```

---

## 📚 Next Steps

1. ✅ Run both migrations
2. ✅ Restart server
3. ✅ Test all endpoints
4. ✅ Update frontend to use `brand_id`
5. ✅ Use Brands API to manage brands

---

**Migration Complete! 🎉**

