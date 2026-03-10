package models

import "time"

// Shop represents a store location
type Shop struct {
	ID        uint      `gorm:"primaryKey;autoIncrement" json:"id"`
	ShopName  string    `gorm:"type:varchar(255);not null;index:idx_shop_name" json:"shop_name"`
	Address   string    `gorm:"type:text;not null" json:"address"`
	CreatedAt time.Time `gorm:"autoCreateTime" json:"created_at"`
	UpdatedAt time.Time `gorm:"autoUpdateTime" json:"updated_at"`
	CreatedBy *uint     `gorm:"index:idx_created_by" json:"created_by,omitempty"`
	Creator   *User     `gorm:"foreignKey:CreatedBy;constraint:OnDelete:SET NULL" json:"creator,omitempty"`
}

// TableName specifies the table name for Shop model
func (Shop) TableName() string {
	return "shops"
}

