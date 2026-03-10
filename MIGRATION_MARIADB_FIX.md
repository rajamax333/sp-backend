# ✅ MariaDB Migration Fix - Step by Step

## 🐛 Error

```
ERROR 1064 (42000): You have an error in your SQL syntax... near 'IF NOT EXISTS'
```

**Cause:** MariaDB doesn't support `IF NOT EXISTS` for `ADD CONSTRAINT`

---

## 🔍 **FIRST: Check Current State**

Run this to see what state your products table is in:

```sql
USE sp_accounts_sales;
source database/migrations/check_products_status.sql;
```

This will show you:
- ✅ Current table structure
- ✅ If brand_id column exists
- ✅ If brand column exists
- ✅ If foreign key exists
- ✅ How many products you have

---

## 🚀 **SOLUTION: Choose Based on Current State**

### **Scenario 1: Fresh Start (brand_id doesn't exist yet)**

**Use:** `migrate_products_clean.sql`

```sql
USE sp_accounts_sales;
source database/migrations/migrate_products_clean.sql;
```

---

### **Scenario 2: Partial Migration (brand_id exists, need to cleanup)**

**First, cleanup:**

```sql
-- Drop foreign key if it exists
ALTER TABLE products DROP FOREIGN KEY IF EXISTS fk_products_brand;

-- Drop index if it exists  
DROP INDEX IF EXISTS idx_brand_id ON products;

-- Drop brand_id column
ALTER TABLE products DROP COLUMN IF EXISTS brand_id;
```

**Then run clean migration:**

```sql
source database/migrations/migrate_products_clean.sql;
```

---

### **Scenario 3: Manual Step-by-Step (if scripts fail)**

Run these commands **one by one** in MySQL:

```sql
USE sp_accounts_sales;

-- 1. Add brand_id column
ALTER TABLE products ADD COLUMN brand_id INT UNSIGNED AFTER product_name;

-- 2. Set default for existing rows
UPDATE products SET brand_id = 1 WHERE brand_id IS NULL;

-- 3. Make NOT NULL
ALTER TABLE products MODIFY COLUMN brand_id INT UNSIGNED NOT NULL DEFAULT 1;

-- 4. Create index
CREATE INDEX idx_brand_id ON products(brand_id);

-- 5. Add foreign key
ALTER TABLE products 
ADD CONSTRAINT fk_products_brand 
FOREIGN KEY (brand_id) REFERENCES brands(id) ON DELETE RESTRICT;

-- 6. Drop old brand column
ALTER TABLE products DROP COLUMN brand;

-- 7. Verify
DESC products;
```

---

## ✅ **Recommended: Complete Reset and Clean Migration**

If you're having issues, do a complete reset:

### **Step 1: Check if you have important product data**

```sql
SELECT COUNT(*) FROM products;
SELECT * FROM products;
```

If you have **0 products** or **test data only**, proceed with reset.

### **Step 2: Complete Reset**

```sql
USE sp_accounts_sales;

-- Drop foreign key if exists
SET @fk = (SELECT COUNT(*) FROM information_schema.TABLE_CONSTRAINTS 
           WHERE CONSTRAINT_SCHEMA = DATABASE() 
           AND TABLE_NAME = 'products' 
           AND CONSTRAINT_NAME = 'fk_products_brand');

SET @sql = IF(@fk > 0, 
    'ALTER TABLE products DROP FOREIGN KEY fk_products_brand', 
    'SELECT 1');
PREPARE stmt FROM @sql;
EXECUTE stmt;
DEALLOCATE PREPARE stmt;

-- Drop index if exists
SET @idx = (SELECT COUNT(*) FROM information_schema.STATISTICS 
            WHERE TABLE_SCHEMA = DATABASE() 
            AND TABLE_NAME = 'products' 
            AND INDEX_NAME = 'idx_brand_id');

SET @sql = IF(@idx > 0, 
    'DROP INDEX idx_brand_id ON products', 
    'SELECT 1');
PREPARE stmt FROM @sql;
EXECUTE stmt;
DEALLOCATE PREPARE stmt;

-- Drop brand_id column if exists
SET @col = (SELECT COUNT(*) FROM information_schema.COLUMNS 
            WHERE TABLE_SCHEMA = DATABASE() 
            AND TABLE_NAME = 'products' 
            AND COLUMN_NAME = 'brand_id');

SET @sql = IF(@col > 0, 
    'ALTER TABLE products DROP COLUMN brand_id', 
    'SELECT 1');
PREPARE stmt FROM @sql;
EXECUTE stmt;
DEALLOCATE PREPARE stmt;
```

### **Step 3: Run Clean Migration**

```sql
source database/migrations/migrate_products_clean.sql;
```

---

## 📁 **Migration Files Available**

| File | Use Case | Complexity |
|------|----------|------------|
| `check_products_status.sql` | Check current state | Diagnostic |
| `migrate_products_clean.sql` | Fresh/clean migration | ⭐ Simple |
| `migrate_products_simple.sql` | Safe with checks | Medium |
| `migrate_products_to_brand_id_v2.sql` | Full data migration | Complex |

---

## 🧪 **After Migration - Verify**

```sql
-- Check structure
DESC products;

-- Should show:
-- brand_id | int unsigned | NO | MUL | 1 |

-- Check foreign key
SHOW CREATE TABLE products\G

-- Should include:
-- CONSTRAINT `fk_products_brand` FOREIGN KEY (`brand_id`) REFERENCES `brands` (`id`)

-- Test insert
INSERT INTO products (product_name, brand_id, category, type, price, created_by) 
VALUES ('Test Product', 1, 'FCM', '500ml', 25.00, 1);

-- Verify
SELECT p.*, b.name as brand_name 
FROM products p 
JOIN brands b ON p.brand_id = b.id;
```

---

## ⚡ **Quick Fix - Just Do This**

```sql
USE sp_accounts_sales;

-- 1. Check status
source database/migrations/check_products_status.sql;

-- 2. If brand_id doesn't exist, run clean migration
source database/migrations/migrate_products_clean.sql;

-- 3. If brand_id exists, first drop it then run clean migration
-- (See Scenario 2 above)
```

---

## ✅ Summary

| Issue | Status |
|-------|--------|
| MariaDB IF NOT EXISTS error | ✅ Fixed |
| Clean migration created | ✅ Ready |
| Diagnostic script created | ✅ Ready |
| Step-by-step guide | ✅ Complete |

**Run the diagnostic first, then choose the right migration! 🎯**

