package models

import "time"

// Inventory tracks stock levels for products at shops
type Inventory struct {
	ID            uint       `gorm:"primaryKey;autoIncrement" json:"id"`
	ProductID     uint       `gorm:"not null;index:idx_product_id;index:idx_low_stock,priority:1" json:"product_id"`
	ShopID        *uint      `gorm:"index:idx_shop_id" json:"shop_id,omitempty"`
	Quantity      int        `gorm:"not null;default:0;index:idx_quantity;index:idx_low_stock,priority:2" json:"quantity"`
	ReorderLevel  int        `gorm:"default:10" json:"reorder_level"`
	LastRestocked *time.Time `gorm:"default:null" json:"last_restocked,omitempty"`
	CreatedAt     time.Time  `gorm:"autoCreateTime" json:"created_at"`
	UpdatedAt     time.Time  `gorm:"autoUpdateTime" json:"updated_at"`
	Product       Product    `gorm:"foreignKey:ProductID;constraint:OnDelete:CASCADE" json:"product,omitempty"`
	Shop          *Shop      `gorm:"foreignKey:ShopID;constraint:OnDelete:SET NULL" json:"shop,omitempty"`
}

// TableName specifies the table name for Inventory model
func (Inventory) TableName() string {
	return "inventory"
}

