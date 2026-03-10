-- Simple Migration: Add brand_id to products table
-- Use this if you have NO existing products or want a clean start

-- Step 1: Drop foreign key if it exists (cleanup from previous attempts)
SET @fk_exists = (
    SELECT COUNT(*)
    FROM information_schema.TABLE_CONSTRAINTS
    WHERE CONSTRAINT_SCHEMA = DATABASE()
    AND TABLE_NAME = 'products'
    AND CONSTRAINT_NAME = 'fk_products_brand'
);

SET @drop_fk = IF(@fk_exists > 0,
    'ALTER TABLE products DROP FOREIGN KEY fk_products_brand',
    'SELECT "No FK to drop" AS info'
);
PREPARE stmt FROM @drop_fk;
EXECUTE stmt;
DEALLOCATE PREPARE stmt;

-- Step 2: Add brand_id column if it doesn't exist
SET @column_exists = (
    SELECT COUNT(*)
    FROM information_schema.COLUMNS
    WHERE TABLE_SCHEMA = DATABASE()
    AND TABLE_NAME = 'products'
    AND COLUMN_NAME = 'brand_id'
);

SET @add_column = IF(@column_exists = 0,
    'ALTER TABLE products ADD COLUMN brand_id INT UNSIGNED AFTER product_name',
    'SELECT "Column already exists" AS info'
);
PREPARE stmt FROM @add_column;
EXECUTE stmt;
DEALLOCATE PREPARE stmt;

-- Step 3: Create index if it doesn't exist
SET @index_exists = (
    SELECT COUNT(*)
    FROM information_schema.STATISTICS
    WHERE TABLE_SCHEMA = DATABASE()
    AND TABLE_NAME = 'products'
    AND INDEX_NAME = 'idx_brand_id'
);

SET @create_index = IF(@index_exists = 0,
    'CREATE INDEX idx_brand_id ON products(brand_id)',
    'SELECT "Index already exists" AS info'
);
PREPARE stmt FROM @create_index;
EXECUTE stmt;
DEALLOCATE PREPARE stmt;

-- Step 4: Make brand_id NOT NULL with default value
ALTER TABLE products MODIFY COLUMN brand_id INT UNSIGNED NOT NULL DEFAULT 1;

-- Step 5: Add foreign key constraint
ALTER TABLE products
ADD CONSTRAINT fk_products_brand
FOREIGN KEY (brand_id) REFERENCES brands(id) ON DELETE RESTRICT;

-- Step 6: Drop old brand column if it exists
SET @brand_col_exists = (
    SELECT COUNT(*)
    FROM information_schema.COLUMNS
    WHERE TABLE_SCHEMA = DATABASE()
    AND TABLE_NAME = 'products'
    AND COLUMN_NAME = 'brand'
);

SET @drop_brand = IF(@brand_col_exists > 0,
    'ALTER TABLE products DROP COLUMN brand',
    'SELECT "Brand column already dropped" AS info'
);
PREPARE stmt FROM @drop_brand;
EXECUTE stmt;
DEALLOCATE PREPARE stmt;

-- Step 7: Show result
DESC products;

