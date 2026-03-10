package database

import (
	"sp-shop-be/models"

	"gorm.io/gorm"
)

type AuditLogRepository struct {
	db *gorm.DB
}

// NewAuditLogRepository creates a new audit log repository instance
func NewAuditLogRepository() *AuditLogRepository {
	return &AuditLogRepository{db: DB}
}

// FindAll retrieves all audit logs
func (r *AuditLogRepository) FindAll() ([]models.AuditLog, error) {
	var auditLogs []models.AuditLog
	result := r.db.Preload("User").Order("created_at DESC").Find(&auditLogs)
	return auditLogs, result.Error
}

// FindByID retrieves an audit log by ID
func (r *AuditLogRepository) FindByID(id uint) (*models.AuditLog, error) {
	var auditLog models.AuditLog
	result := r.db.Preload("User").First(&auditLog, id)
	if result.Error != nil {
		return nil, result.Error
	}
	return &auditLog, nil
}

// FindByEntity retrieves audit logs for a specific entity
func (r *AuditLogRepository) FindByEntity(entityType string, entityID uint) ([]models.AuditLog, error) {
	var auditLogs []models.AuditLog
	result := r.db.Where("entity_type = ? AND entity_id = ?", entityType, entityID).
		Preload("User").
		Order("created_at DESC").
		Find(&auditLogs)
	return auditLogs, result.Error
}

// FindByUser retrieves audit logs for a specific user
func (r *AuditLogRepository) FindByUser(userID uint) ([]models.AuditLog, error) {
	var auditLogs []models.AuditLog
	result := r.db.Where("user_id = ?", userID).
		Preload("User").
		Order("created_at DESC").
		Find(&auditLogs)
	return auditLogs, result.Error
}

// FindByAction retrieves audit logs by action type
func (r *AuditLogRepository) FindByAction(action string) ([]models.AuditLog, error) {
	var auditLogs []models.AuditLog
	result := r.db.Where("action = ?", action).
		Preload("User").
		Order("created_at DESC").
		Find(&auditLogs)
	return auditLogs, result.Error
}

// Exists checks if an audit log exists by ID
func (r *AuditLogRepository) Exists(id uint) (bool, error) {
	var count int64
	err := r.db.Model(&models.AuditLog{}).Where("id = ?", id).Count(&count).Error
	return count > 0, err
}

// Create creates a new audit log
func (r *AuditLogRepository) Create(auditLog *models.AuditLog) error {
	return r.db.Create(auditLog).Error
}

// Update updates an audit log
func (r *AuditLogRepository) Update(id uint, updates map[string]interface{}) error {
	return r.db.Model(&models.AuditLog{}).Where("id = ?", id).Updates(updates).Error
}

// Delete deletes an audit log
func (r *AuditLogRepository) Delete(id uint) error {
	return r.db.Delete(&models.AuditLog{}, id).Error
}
