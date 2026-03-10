package models

import "time"

// Product represents a milk product in the catalog
type Product struct {
	ID          uint      `gorm:"primaryKey;autoIncrement" json:"id"`
	ProductName string    `gorm:"type:varchar(255);not null" json:"product_name"`
	BrandID     uint      `gorm:"not null;index:idx_brand_id" json:"brand_id"`
	Brand       Brand     `gorm:"foreignKey:BrandID;constraint:OnDelete:RESTRICT" json:"brand,omitempty"`
	Category    string    `gorm:"type:enum('FCM','SM');not null;index:idx_category" json:"category"`
	Type        string    `gorm:"type:enum('100ml','200ml','500ml','1L','2L');not null" json:"type"`
	Description string    `gorm:"type:text" json:"description,omitempty"`
	Price       float64   `gorm:"type:decimal(10,2);not null" json:"price"`
	ImageURL    string    `gorm:"type:varchar(500);column:image_url" json:"image_url,omitempty"`
	CreatedAt   time.Time `gorm:"autoCreateTime" json:"created_at"`
	UpdatedAt   time.Time `gorm:"autoUpdateTime" json:"updated_at"`
	CreatedBy   *uint     `gorm:"index:idx_created_by" json:"created_by,omitempty"`
	Creator     *User     `gorm:"foreignKey:CreatedBy;constraint:OnDelete:SET NULL" json:"creator,omitempty"`
}

// TableName specifies the table name for Product model
func (Product) TableName() string {
	return "products"
}
