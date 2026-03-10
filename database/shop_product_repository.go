package database

import (
	"sp-shop-be/models"

	"gorm.io/gorm"
)

type ShopProductRepository struct {
	db *gorm.DB
}

// NewShopProductRepository creates a new shop product repository instance
func NewShopProductRepository() *ShopProductRepository {
	return &ShopProductRepository{db: DB}
}

// FindAll retrieves all shop-product relationships
func (r *ShopProductRepository) FindAll() ([]models.ShopProduct, error) {
	var shopProducts []models.ShopProduct
	result := r.db.Preload("Shop").Preload("Product").Find(&shopProducts)
	return shopProducts, result.Error
}

// FindByID retrieves a shop-product relationship by ID
func (r *ShopProductRepository) FindByID(id uint) (*models.ShopProduct, error) {
	var shopProduct models.ShopProduct
	result := r.db.Preload("Shop").Preload("Product").First(&shopProduct, id)
	if result.Error != nil {
		return nil, result.Error
	}
	return &shopProduct, nil
}

// FindProductsByShop retrieves all products for a specific shop
func (r *ShopProductRepository) FindProductsByShop(shopID uint) ([]models.Product, error) {
	var products []models.Product
	result := r.db.Table("products").
		Joins("INNER JOIN shop_products ON shop_products.product_id = products.id").
		Where("shop_products.shop_id = ?", shopID).
		Find(&products)
	return products, result.Error
}

// FindShopsByProduct retrieves all shops that sell a specific product
func (r *ShopProductRepository) FindShopsByProduct(productID uint) ([]models.Shop, error) {
	var shops []models.Shop
	result := r.db.Table("shops").
		Joins("INNER JOIN shop_products ON shop_products.shop_id = shops.id").
		Where("shop_products.product_id = ?", productID).
		Find(&shops)
	return shops, result.Error
}

// ExistsByShopAndProduct checks if a shop-product relationship exists
func (r *ShopProductRepository) ExistsByShopAndProduct(shopID, productID uint) (bool, error) {
	var count int64
	err := r.db.Model(&models.ShopProduct{}).
		Where("shop_id = ? AND product_id = ?", shopID, productID).
		Count(&count).Error
	return count > 0, err
}

// Create creates a new shop-product relationship
func (r *ShopProductRepository) Create(shopProduct *models.ShopProduct) error {
	return r.db.Create(shopProduct).Error
}

// Delete deletes a shop-product relationship
func (r *ShopProductRepository) Delete(shopID, productID uint) error {
	return r.db.Where("shop_id = ? AND product_id = ?", shopID, productID).
		Delete(&models.ShopProduct{}).Error
}

// Exists checks if a shop-product relationship exists by ID
func (r *ShopProductRepository) Exists(id uint) (bool, error) {
	var count int64
	err := r.db.Model(&models.ShopProduct{}).Where("id = ?", id).Count(&count).Error
	return count > 0, err
}

