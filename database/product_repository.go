package database

import (
	"sp-shop-be/models"

	"gorm.io/gorm"
)

type ProductRepository struct {
	db *gorm.DB
}

// NewProductRepository creates a new product repository instance
func NewProductRepository() *ProductRepository {
	return &ProductRepository{db: DB}
}

// FindAll retrieves all products
func (r *ProductRepository) FindAll() ([]models.Product, error) {
	var products []models.Product
	result := r.db.Preload("Brand").Find(&products)
	return products, result.Error
}

// FindByID retrieves a product by ID
func (r *ProductRepository) FindByID(id uint) (*models.Product, error) {
	var product models.Product
	result := r.db.Preload("Brand").First(&product, id)
	if result.Error != nil {
		return nil, result.Error
	}
	return &product, nil
}

// FindByBrandID retrieves products by brand ID
func (r *ProductRepository) FindByBrandID(brandID uint) ([]models.Product, error) {
	var products []models.Product
	result := r.db.Preload("Brand").Where("brand_id = ?", brandID).Find(&products)
	return products, result.Error
}

// FindByBrand retrieves products by brand name (for backward compatibility)
func (r *ProductRepository) FindByBrand(brandName string) ([]models.Product, error) {
	var products []models.Product
	result := r.db.Preload("Brand").
		Joins("INNER JOIN brands ON brands.id = products.brand_id").
		Where("brands.name = ?", brandName).
		Find(&products)
	return products, result.Error
}

// FindByCategory retrieves products by category
func (r *ProductRepository) FindByCategory(category string) ([]models.Product, error) {
	var products []models.Product
	result := r.db.Preload("Brand").Where("category = ?", category).Find(&products)
	return products, result.Error
}

// Exists checks if a product exists by ID
func (r *ProductRepository) Exists(id uint) (bool, error) {
	var count int64
	err := r.db.Model(&models.Product{}).Where("id = ?", id).Count(&count).Error
	return count > 0, err
}

// Create creates a new product
func (r *ProductRepository) Create(product *models.Product) error {
	return r.db.Create(product).Error
}

// Update updates a product
func (r *ProductRepository) Update(id uint, updates map[string]interface{}) error {
	return r.db.Model(&models.Product{}).Where("id = ?", id).Updates(updates).Error
}

// Delete deletes a product
func (r *ProductRepository) Delete(id uint) error {
	return r.db.Delete(&models.Product{}, id).Error
}
