package models

import "time"

// User represents a user in the system
type User struct {
	ID           uint       `gorm:"primaryKey;autoIncrement" json:"id"`
	Name         string     `gorm:"type:varchar(255);not null" json:"name"`
	Email        string     `gorm:"type:varchar(255);uniqueIndex:idx_email;not null" json:"email"`
	PasswordHash string     `gorm:"type:varchar(255);not null;column:password_hash" json:"-"`
	Role         string     `gorm:"type:enum('admin','user');default:'user';index:idx_role" json:"role"`
	CreatedAt    time.Time  `gorm:"autoCreateTime" json:"created_at"`
	UpdatedAt    time.Time  `gorm:"autoUpdateTime" json:"updated_at"`
	LastLogin    *time.Time `gorm:"default:null" json:"last_login,omitempty"`
	IsActive     bool       `gorm:"default:true" json:"is_active"`
}

// TableName specifies the table name for User model
func (User) TableName() string {
	return "users"
}
