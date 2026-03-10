package services

import (
	"errors"
	"sp-shop-be/database"
	"sp-shop-be/models"
)

type AuditLogService struct {
	repo *database.AuditLogRepository
}

// NewAuditLogService creates a new audit log service instance
func NewAuditLogService() *AuditLogService {
	return &AuditLogService{
		repo: database.NewAuditLogRepository(),
	}
}

// GetAllAuditLogs retrieves all audit logs
func (s *AuditLogService) GetAllAuditLogs() ([]models.AuditLog, error) {
	return s.repo.FindAll()
}

// GetAuditLogByID retrieves an audit log by ID
func (s *AuditLogService) GetAuditLogByID(id uint) (*models.AuditLog, error) {
	if id == 0 {
		return nil, errors.New("invalid audit log ID")
	}

	log, err := s.repo.FindByID(id)
	if err != nil {
		return nil, errors.New("audit log not found")
	}
	return log, nil
}

// GetAuditLogsByEntity retrieves audit logs for a specific entity
func (s *AuditLogService) GetAuditLogsByEntity(entityType string, entityID uint) ([]models.AuditLog, error) {
	// Business logic: Validate inputs
	if entityType == "" {
		return nil, errors.New("entity type is required")
	}
	if entityID == 0 {
		return nil, errors.New("entity ID is required")
	}

	return s.repo.FindByEntity(entityType, entityID)
}

// GetAuditLogsByUser retrieves audit logs for a specific user
func (s *AuditLogService) GetAuditLogsByUser(userID uint) ([]models.AuditLog, error) {
	if userID == 0 {
		return nil, errors.New("user ID is required")
	}

	return s.repo.FindByUser(userID)
}

// GetAuditLogsByAction retrieves audit logs by action type
func (s *AuditLogService) GetAuditLogsByAction(action string) ([]models.AuditLog, error) {
	if action == "" {
		return nil, errors.New("action is required")
	}

	return s.repo.FindByAction(action)
}

// CreateAuditLog creates a new audit log entry
func (s *AuditLogService) CreateAuditLog(log *models.AuditLog) error {
	// Business logic: Validate audit log data
	if log.EntityType == "" {
		return errors.New("entity type is required")
	}
	if log.Action == "" {
		return errors.New("action is required")
	}

	return s.repo.Create(log)
}
