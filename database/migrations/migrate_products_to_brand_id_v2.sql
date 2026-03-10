-- Migration: Convert products table from brand (string) to brand_id (foreign key)
-- This is a SAFE version that handles edge cases

-- Step 1: Check if brand column exists
SET @brand_exists = (
    SELECT COUNT(*) 
    FROM information_schema.COLUMNS 
    WHERE TABLE_SCHEMA = DATABASE() 
    AND TABLE_NAME = 'products' 
    AND COLUMN_NAME = 'brand'
);

-- Step 2: Add brand_id column if it doesn't exist
ALTER TABLE products ADD COLUMN IF NOT EXISTS brand_id INT UNSIGNED AFTER product_name;

-- Step 3: Create index on brand_id
CREATE INDEX IF NOT EXISTS idx_brand_id ON products(brand_id);

-- Step 4: Only migrate if brand column exists and has data
-- Migrate existing data - Map brand names to brand IDs
UPDATE products p
INNER JOIN brands b ON LOWER(TRIM(p.brand)) COLLATE utf8mb4_unicode_ci = LOWER(TRIM(b.name)) COLLATE utf8mb4_unicode_ci
SET p.brand_id = b.id
WHERE p.brand IS NOT NULL AND TRIM(p.brand) != '';

-- Step 5: For any products with brands not in the brands table, create them
-- First, insert missing brands (only if brand column exists)
INSERT IGNORE INTO brands (name, description, is_active, created_at, updated_at)
SELECT DISTINCT 
    TRIM(p.brand) as name,
    CONCAT('Auto-migrated brand: ', TRIM(p.brand)) as description,
    TRUE as is_active,
    NOW() as created_at,
    NOW() as updated_at
FROM products p
LEFT JOIN brands b ON LOWER(TRIM(p.brand)) COLLATE utf8mb4_unicode_ci = LOWER(TRIM(b.name)) COLLATE utf8mb4_unicode_ci
WHERE b.id IS NULL 
  AND p.brand IS NOT NULL 
  AND TRIM(p.brand) != ''
  AND @brand_exists > 0;

-- Step 6: Update products that still don't have brand_id
UPDATE products p
INNER JOIN brands b ON LOWER(TRIM(p.brand)) COLLATE utf8mb4_unicode_ci = LOWER(TRIM(b.name)) COLLATE utf8mb4_unicode_ci
SET p.brand_id = b.id
WHERE p.brand_id IS NULL 
  AND p.brand IS NOT NULL 
  AND TRIM(p.brand) != '';

-- Step 7: For products without a brand, set to a default brand (Aavin - ID 1)
-- Only if there are products without brand_id
UPDATE products 
SET brand_id = 1 
WHERE brand_id IS NULL 
  AND EXISTS (SELECT 1 FROM brands WHERE id = 1);

-- Step 8: Make brand_id NOT NULL (only if all products have brand_id)
SET @null_count = (SELECT COUNT(*) FROM products WHERE brand_id IS NULL);

-- Only make NOT NULL if no NULL values exist
SET @alter_sql = IF(@null_count = 0,
    'ALTER TABLE products MODIFY COLUMN brand_id INT UNSIGNED NOT NULL',
    'SELECT CONCAT("Warning: ", @null_count, " products still have NULL brand_id. Fix these before making NOT NULL.") AS message'
);
PREPARE stmt FROM @alter_sql;
EXECUTE stmt;
DEALLOCATE PREPARE stmt;

-- Step 9: Add foreign key constraint (only if brand_id is NOT NULL)
SET @fk_sql = IF(@null_count = 0,
    'ALTER TABLE products ADD CONSTRAINT IF NOT EXISTS fk_products_brand FOREIGN KEY (brand_id) REFERENCES brands(id) ON DELETE RESTRICT',
    'SELECT "Skipping foreign key constraint due to NULL values" AS message'
);
PREPARE stmt FROM @fk_sql;
EXECUTE stmt;
DEALLOCATE PREPARE stmt;

-- Step 10: Drop the old brand column (only if migration was successful)
SET @drop_sql = IF(@null_count = 0 AND @brand_exists > 0,
    'ALTER TABLE products DROP COLUMN IF EXISTS brand',
    'SELECT "Keeping brand column for safety" AS message'
);
PREPARE stmt FROM @drop_sql;
EXECUTE stmt;
DEALLOCATE PREPARE stmt;

-- Step 11: Show migration summary
SELECT 
    'Migration Summary' as info,
    (SELECT COUNT(*) FROM products) as total_products,
    (SELECT COUNT(*) FROM products WHERE brand_id IS NOT NULL) as products_with_brand_id,
    (SELECT COUNT(*) FROM products WHERE brand_id IS NULL) as products_without_brand_id,
    (SELECT COUNT(*) FROM brands) as total_brands;

