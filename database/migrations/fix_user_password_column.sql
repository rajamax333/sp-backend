-- Fix the users table to use password_hash instead of password
-- This migration renames the password column to password_hash

USE sp_accounts_sales;

-- Show current structure
SELECT 'Current users table structure:' as '';
DESCRIBE users;

-- Rename password column to password_hash
SELECT 'Renaming password column to password_hash...' as '';
ALTER TABLE users
CHANGE COLUMN password password_hash VARCHAR(255) NOT NULL;

-- Verify the change
SELECT 'Updated users table structure:' as '';
DESCRIBE users;

SELECT 'Migration completed successfully!' as '';

