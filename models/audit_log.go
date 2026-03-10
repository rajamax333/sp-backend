package models

import (
	"database/sql/driver"
	"encoding/json"
	"time"
)

// JSON is a custom type for handling JSON fields
type JSON map[string]interface{}

// Value implements the driver.Valuer interface
func (j JSON) Value() (driver.Value, error) {
	if j == nil {
		return nil, nil
	}
	return json.Marshal(j)
}

// Scan implements the sql.Scanner interface
func (j *JSON) Scan(value interface{}) error {
	if value == nil {
		*j = nil
		return nil
	}
	bytes, ok := value.([]byte)
	if !ok {
		return nil
	}
	return json.Unmarshal(bytes, j)
}

// AuditLog tracks all important actions for security and compliance
type AuditLog struct {
	ID         uint      `gorm:"primaryKey;autoIncrement" json:"id"`
	UserID     *uint     `gorm:"index:idx_user_id" json:"user_id,omitempty"`
	Action     string    `gorm:"type:varchar(100);not null;index:idx_action" json:"action"`
	EntityType string    `gorm:"type:varchar(50);not null;index:idx_entity,priority:1" json:"entity_type"`
	EntityID   *uint     `gorm:"index:idx_entity,priority:2" json:"entity_id,omitempty"`
	OldValue   JSON      `gorm:"type:json" json:"old_value,omitempty"`
	NewValue   JSON      `gorm:"type:json" json:"new_value,omitempty"`
	IPAddress  string    `gorm:"type:varchar(45)" json:"ip_address,omitempty"`
	CreatedAt  time.Time `gorm:"autoCreateTime;index:idx_created_at" json:"created_at"`
	User       *User     `gorm:"foreignKey:UserID;constraint:OnDelete:SET NULL" json:"user,omitempty"`
}

// TableName specifies the table name for AuditLog model
func (AuditLog) TableName() string {
	return "audit_logs"
}

