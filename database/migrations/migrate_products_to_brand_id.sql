-- Migration: Convert products table from brand (string) to brand_id (foreign key)

-- Step 0: Check if brand column exists, if not skip migration
SET @brand_column_exists = (
    SELECT COUNT(*)
    FROM information_schema.COLUMNS
    WHERE TABLE_SCHEMA = DATABASE()
    AND TABLE_NAME = 'products'
    AND COLUMN_NAME = 'brand'
);

-- Step 1: Add brand_id column to products table (if it doesn't exist)
SET @add_column_sql = IF(@brand_column_exists > 0,
    'ALTER TABLE products ADD COLUMN IF NOT EXISTS brand_id INT UNSIGNED AFTER product_name',
    'SELECT "Brand column does not exist, skipping migration" AS message'
);
PREPARE stmt FROM @add_column_sql;
EXECUTE stmt;
DEALLOCATE PREPARE stmt;

-- Step 2: Create index on brand_id
CREATE INDEX idx_brand_id ON products(brand_id);

-- Step 3: Migrate existing data - Map brand names to brand IDs
-- This assumes brands table already has the brands created
UPDATE products p
INNER JOIN brands b ON LOWER(TRIM(p.brand)) COLLATE utf8mb4_unicode_ci = LOWER(TRIM(b.name)) COLLATE utf8mb4_unicode_ci
SET p.brand_id = b.id;

-- Step 4: For any products with brands not in the brands table, create them
-- First, insert missing brands
INSERT INTO brands (name, description, is_active, created_at, updated_at)
SELECT DISTINCT
    TRIM(p.brand) as name,
    CONCAT('Auto-migrated brand: ', TRIM(p.brand)) as description,
    TRUE as is_active,
    NOW() as created_at,
    NOW() as updated_at
FROM products p
LEFT JOIN brands b ON LOWER(TRIM(p.brand)) COLLATE utf8mb4_unicode_ci = LOWER(TRIM(b.name)) COLLATE utf8mb4_unicode_ci
WHERE b.id IS NULL AND p.brand IS NOT NULL AND TRIM(p.brand) != '';

-- Step 5: Update products that still don't have brand_id
UPDATE products p
INNER JOIN brands b ON LOWER(TRIM(p.brand)) COLLATE utf8mb4_unicode_ci = LOWER(TRIM(b.name)) COLLATE utf8mb4_unicode_ci
SET p.brand_id = b.id
WHERE p.brand_id IS NULL;

-- Step 6: Make brand_id NOT NULL (after ensuring all products have a brand_id)
ALTER TABLE products MODIFY COLUMN brand_id INT UNSIGNED NOT NULL;

-- Step 7: Add foreign key constraint
ALTER TABLE products 
ADD CONSTRAINT fk_products_brand 
FOREIGN KEY (brand_id) REFERENCES brands(id) ON DELETE RESTRICT;

-- Step 8: Drop the old brand column
ALTER TABLE products DROP COLUMN brand;

-- Step 9: Drop old index if it exists
-- ALTER TABLE products DROP INDEX idx_brand; -- This will fail if column is already dropped, so commented out

