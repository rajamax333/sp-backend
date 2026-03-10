package database

import (
	"sp-shop-be/models"

	"gorm.io/gorm"
)

type BrandRepository struct {
	db *gorm.DB
}

// NewBrandRepository creates a new brand repository instance
func NewBrandRepository() *BrandRepository {
	return &BrandRepository{db: DB}
}

// FindAll retrieves all brands
func (r *BrandRepository) FindAll() ([]models.Brand, error) {
	var brands []models.Brand
	result := r.db.Order("name ASC").Find(&brands)
	return brands, result.Error
}

// FindActive retrieves all active brands
func (r *BrandRepository) FindActive() ([]models.Brand, error) {
	var brands []models.Brand
	result := r.db.Where("is_active = ?", true).Order("name ASC").Find(&brands)
	return brands, result.Error
}

// FindByID retrieves a brand by ID
func (r *BrandRepository) FindByID(id uint) (*models.Brand, error) {
	var brand models.Brand
	result := r.db.First(&brand, id)
	if result.Error != nil {
		return nil, result.Error
	}
	return &brand, nil
}

// FindByName retrieves a brand by name
func (r *BrandRepository) FindByName(name string) (*models.Brand, error) {
	var brand models.Brand
	result := r.db.Where("name = ?", name).First(&brand)
	if result.Error != nil {
		return nil, result.Error
	}
	return &brand, nil
}

// Exists checks if a brand exists by ID
func (r *BrandRepository) Exists(id uint) (bool, error) {
	var count int64
	err := r.db.Model(&models.Brand{}).Where("id = ?", id).Count(&count).Error
	return count > 0, err
}

// ExistsByName checks if a brand exists by name
func (r *BrandRepository) ExistsByName(name string) (bool, error) {
	var count int64
	err := r.db.Model(&models.Brand{}).Where("name = ?", name).Count(&count).Error
	return count > 0, err
}

// Create creates a new brand
func (r *BrandRepository) Create(brand *models.Brand) error {
	return r.db.Create(brand).Error
}

// Update updates a brand
func (r *BrandRepository) Update(id uint, updates map[string]interface{}) error {
	return r.db.Model(&models.Brand{}).Where("id = ?", id).Updates(updates).Error
}

// Delete deletes a brand (soft delete by setting is_active to false)
func (r *BrandRepository) Delete(id uint) error {
	return r.db.Model(&models.Brand{}).Where("id = ?", id).Update("is_active", false).Error
}

// HardDelete permanently deletes a brand
func (r *BrandRepository) HardDelete(id uint) error {
	return r.db.Delete(&models.Brand{}, id).Error
}

