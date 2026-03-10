package database

import (
	"sp-shop-be/models"

	"gorm.io/gorm"
)

type InventoryRepository struct {
	db *gorm.DB
}

// NewInventoryRepository creates a new inventory repository instance
func NewInventoryRepository() *InventoryRepository {
	return &InventoryRepository{db: DB}
}

// FindAll retrieves all inventory records
func (r *InventoryRepository) FindAll() ([]models.Inventory, error) {
	var inventories []models.Inventory
	result := r.db.Preload("Product").Preload("Shop").Find(&inventories)
	return inventories, result.Error
}

// FindByID retrieves an inventory record by ID
func (r *InventoryRepository) FindByID(id uint) (*models.Inventory, error) {
	var inventory models.Inventory
	result := r.db.Preload("Product").Preload("Shop").First(&inventory, id)
	if result.Error != nil {
		return nil, result.Error
	}
	return &inventory, nil
}

// FindByShop retrieves inventory for a specific shop
func (r *InventoryRepository) FindByShop(shopID uint) ([]models.Inventory, error) {
	var inventories []models.Inventory
	result := r.db.Preload("Product").Preload("Shop").Where("shop_id = ?", shopID).Find(&inventories)
	return inventories, result.Error
}

// FindByProduct retrieves inventory for a specific product
func (r *InventoryRepository) FindByProduct(productID uint) ([]models.Inventory, error) {
	var inventories []models.Inventory
	result := r.db.Preload("Product").Preload("Shop").Where("product_id = ?", productID).Find(&inventories)
	return inventories, result.Error
}

// FindLowStock retrieves items with quantity below reorder level
func (r *InventoryRepository) FindLowStock() ([]models.Inventory, error) {
	var inventories []models.Inventory
	result := r.db.Preload("Product").Preload("Shop").Where("quantity < reorder_level").Find(&inventories)
	return inventories, result.Error
}

// Create creates a new inventory record
func (r *InventoryRepository) Create(inventory *models.Inventory) error {
	return r.db.Create(inventory).Error
}

// Update updates an inventory record
func (r *InventoryRepository) Update(id uint, updates map[string]interface{}) error {
	return r.db.Model(&models.Inventory{}).Where("id = ?", id).Updates(updates).Error
}

// Exists checks if an inventory record exists
func (r *InventoryRepository) Exists(id uint) (bool, error) {
	var count int64
	err := r.db.Model(&models.Inventory{}).Where("id = ?", id).Count(&count).Error
	return count > 0, err
}

// Delete deletes an inventory record
func (r *InventoryRepository) Delete(id uint) error {
	return r.db.Delete(&models.Inventory{}, id).Error
}

