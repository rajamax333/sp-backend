-- Create brands table
CREATE TABLE IF NOT EXISTS brands (
    id INT UNSIGNED AUTO_INCREMENT PRIMARY KEY,
    name VARCHAR(100) NOT NULL UNIQUE,
    description TEXT,
    logo_url VARCHAR(500),
    is_active BOOLEAN DEFAULT TRUE,
    created_at TIMESTAMP DEFAULT CURRENT_TIMESTAMP,
    updated_at TIMESTAMP DEFAULT CURRENT_TIMESTAMP ON UPDATE CURRENT_TIMESTAMP,
    created_by INT UNSIGNED DEFAULT NULL,

    INDEX idx_brand_name (name),
    INDEX idx_is_active (is_active),
    INDEX idx_created_by (created_by)
) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4 COLLATE=utf8mb4_unicode_ci;

-- Insert sample brands
INSERT INTO brands (name, description, logo_url, is_active, created_by) VALUES
('Aavin', 'Tamil Nadu Cooperative Milk Producers'' Federation', 'https://example.com/logos/aavin.png', TRUE, NULL),
('Amul', 'Gujarat Cooperative Milk Marketing Federation', 'https://example.com/logos/amul.png', TRUE, NULL),
('Nandini', 'Karnataka Milk Federation', 'https://example.com/logos/nandini.png', TRUE, NULL),
('Heritage', 'Heritage Foods Limited', 'https://example.com/logos/heritage.png', TRUE, NULL),
('Mother Dairy', 'Mother Dairy Fruit & Vegetable Pvt. Ltd.', 'https://example.com/logos/mother-dairy.png', TRUE, NULL);

