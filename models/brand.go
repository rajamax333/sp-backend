package models

import "time"

// Brand represents a milk brand in the system
type Brand struct {
	ID          uint      `gorm:"primaryKey;autoIncrement" json:"id"`
	Name        string    `gorm:"type:varchar(100);not null;unique;index:idx_brand_name" json:"name"`
	Description string    `gorm:"type:text" json:"description,omitempty"`
	LogoURL     string    `gorm:"type:varchar(500);column:logo_url" json:"logo_url,omitempty"`
	IsActive    bool      `gorm:"default:true;index:idx_is_active" json:"is_active"`
	CreatedAt   time.Time `gorm:"autoCreateTime" json:"created_at"`
	UpdatedAt   time.Time `gorm:"autoUpdateTime" json:"updated_at"`
	CreatedBy   *uint     `gorm:"index:idx_created_by" json:"created_by,omitempty"`
	Creator     *User     `gorm:"foreignKey:CreatedBy;constraint:OnDelete:SET NULL" json:"creator,omitempty"`
}

// TableName specifies the table name for Brand model
func (Brand) TableName() string {
	return "brands"
}

