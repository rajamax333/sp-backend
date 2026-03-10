package models

import "time"

// ShopProduct represents the many-to-many relationship between shops and products
type ShopProduct struct {
	ID        uint      `gorm:"primaryKey;autoIncrement" json:"id"`
	ShopID    uint      `gorm:"not null;index:idx_shop_id;uniqueIndex:unique_shop_product,priority:1" json:"shop_id"`
	ProductID uint      `gorm:"not null;index:idx_product_id;uniqueIndex:unique_shop_product,priority:2" json:"product_id"`
	CreatedAt time.Time `gorm:"autoCreateTime" json:"created_at"`
	Shop      Shop      `gorm:"foreignKey:ShopID;constraint:OnDelete:CASCADE" json:"shop,omitempty"`
	Product   Product   `gorm:"foreignKey:ProductID;constraint:OnDelete:CASCADE" json:"product,omitempty"`
}

// TableName specifies the table name for ShopProduct model
func (ShopProduct) TableName() string {
	return "shop_products"
}

