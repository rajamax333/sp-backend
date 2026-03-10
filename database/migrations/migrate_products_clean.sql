-- Clean Migration: Add brand_id to products table
-- Run this on a FRESH products table (no previous migration attempts)

-- Step 1: Add brand_id column
ALTER TABLE products ADD COLUMN brand_id INT UNSIGNED AFTER product_name;

-- Step 2: Set default value for existing rows (if any)
UPDATE products SET brand_id = 1 WHERE brand_id IS NULL;

-- Step 3: Make brand_id NOT NULL
ALTER TABLE products MODIFY COLUMN brand_id INT UNSIGNED NOT NULL DEFAULT 1;

-- Step 4: Create index
CREATE INDEX idx_brand_id ON products(brand_id);

-- Step 5: Add foreign key constraint
ALTER TABLE products 
ADD CONSTRAINT fk_products_brand 
FOREIGN KEY (brand_id) REFERENCES brands(id) ON DELETE RESTRICT;

-- Step 6: Drop old brand column if it exists
ALTER TABLE products DROP COLUMN brand;

-- Step 7: Show result
SELECT 'Migration completed successfully!' AS status;
DESC products;

