-- Diagnostic: Check current state of products table

SELECT '=== PRODUCTS TABLE STRUCTURE ===' AS info;
DESC products;

SELECT '=== CHECK IF BRAND_ID COLUMN EXISTS ===' AS info;
SELECT COUNT(*) as brand_id_exists
FROM information_schema.COLUMNS 
WHERE TABLE_SCHEMA = DATABASE() 
AND TABLE_NAME = 'products' 
AND COLUMN_NAME = 'brand_id';

SELECT '=== CHECK IF BRAND COLUMN EXISTS ===' AS info;
SELECT COUNT(*) as brand_column_exists
FROM information_schema.COLUMNS 
WHERE TABLE_SCHEMA = DATABASE() 
AND TABLE_NAME = 'products' 
AND COLUMN_NAME = 'brand';

SELECT '=== CHECK IF FOREIGN KEY EXISTS ===' AS info;
SELECT COUNT(*) as fk_exists
FROM information_schema.TABLE_CONSTRAINTS 
WHERE CONSTRAINT_SCHEMA = DATABASE() 
AND TABLE_NAME = 'products' 
AND CONSTRAINT_NAME = 'fk_products_brand';

SELECT '=== CHECK PRODUCT COUNT ===' AS info;
SELECT COUNT(*) as total_products FROM products;

SELECT '=== SAMPLE PRODUCTS (if any) ===' AS info;
SELECT * FROM products LIMIT 5;

