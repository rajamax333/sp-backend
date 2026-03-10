package database

import (
	"sp-shop-be/models"

	"gorm.io/gorm"
)

type ShopRepository struct {
	db *gorm.DB
}

// NewShopRepository creates a new shop repository instance
func NewShopRepository() *ShopRepository {
	return &ShopRepository{db: DB}
}

// FindAll retrieves all shops
func (r *ShopRepository) FindAll() ([]models.Shop, error) {
	var shops []models.Shop
	result := r.db.Preload("Creator").Find(&shops)
	return shops, result.Error
}

// FindByID retrieves a shop by ID
func (r *ShopRepository) FindByID(id uint) (*models.Shop, error) {
	var shop models.Shop
	result := r.db.Preload("Creator").First(&shop, id)
	if result.Error != nil {
		return nil, result.Error
	}
	return &shop, nil
}

// Exists checks if a shop exists by ID
func (r *ShopRepository) Exists(id uint) (bool, error) {
	var count int64
	err := r.db.Model(&models.Shop{}).Where("id = ?", id).Count(&count).Error
	return count > 0, err
}

// Create creates a new shop
func (r *ShopRepository) Create(shop *models.Shop) error {
	return r.db.Create(shop).Error
}

// Update updates a shop
func (r *ShopRepository) Update(id uint, updates map[string]interface{}) error {
	return r.db.Model(&models.Shop{}).Where("id = ?", id).Updates(updates).Error
}

// Delete deletes a shop
func (r *ShopRepository) Delete(id uint) error {
	return r.db.Delete(&models.Shop{}, id).Error
}

