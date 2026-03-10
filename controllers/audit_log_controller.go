package controllers

import (
	"net/http"
	"sp-shop-be/models"
	"sp-shop-be/services"
	"sp-shop-be/utils"
	"strconv"

	"github.com/gin-gonic/gin"
)

type AuditLogController struct {
	auditLogService *services.AuditLogService
}

// NewAuditLogController creates a new audit log controller instance
func NewAuditLogController() *AuditLogController {
	return &AuditLogController{
		auditLogService: services.NewAuditLogService(),
	}
}

// GetAllAuditLogs handles GET request to retrieve all audit logs
func (ctrl *AuditLogController) GetAllAuditLogs(c *gin.Context) {
	// Check for query parameters
	entityType := c.Query("entity_type")
	entityID := c.Query("entity_id")
	userID := c.Query("user_id")
	action := c.Query("action")

	var logs []models.AuditLog
	var err error

	if entityType != "" && entityID != "" {
		id, parseErr := strconv.ParseUint(entityID, 10, 32)
		if parseErr != nil {
			utils.ErrorResponse(c, http.StatusBadRequest, "Invalid entity ID", parseErr)
			return
		}
		logs, err = ctrl.auditLogService.GetAuditLogsByEntity(entityType, uint(id))
	} else if userID != "" {
		id, parseErr := strconv.ParseUint(userID, 10, 32)
		if parseErr != nil {
			utils.ErrorResponse(c, http.StatusBadRequest, "Invalid user ID", parseErr)
			return
		}
		logs, err = ctrl.auditLogService.GetAuditLogsByUser(uint(id))
	} else if action != "" {
		logs, err = ctrl.auditLogService.GetAuditLogsByAction(action)
	} else {
		logs, err = ctrl.auditLogService.GetAllAuditLogs()
	}

	if err != nil {
		utils.ErrorResponse(c, http.StatusInternalServerError, "Failed to fetch audit logs", err)
		return
	}

	utils.SuccessResponse(c, http.StatusOK, "Audit logs retrieved successfully", logs)
}

// GetAuditLogByID handles GET request to retrieve an audit log by ID
func (ctrl *AuditLogController) GetAuditLogByID(c *gin.Context) {
	id, err := strconv.ParseUint(c.Param("id"), 10, 32)
	if err != nil {
		utils.ErrorResponse(c, http.StatusBadRequest, "Invalid audit log ID", err)
		return
	}

	log, err := ctrl.auditLogService.GetAuditLogByID(uint(id))
	if err != nil {
		utils.ErrorResponse(c, http.StatusNotFound, "Audit log not found", err)
		return
	}

	utils.SuccessResponse(c, http.StatusOK, "Audit log retrieved successfully", log)
}

// CreateAuditLog handles POST request to create a new audit log entry
func (ctrl *AuditLogController) CreateAuditLog(c *gin.Context) {
	var log models.AuditLog
	if err := c.ShouldBindJSON(&log); err != nil {
		utils.ErrorResponse(c, http.StatusBadRequest, "Invalid request body", err)
		return
	}

	if err := ctrl.auditLogService.CreateAuditLog(&log); err != nil {
		utils.ErrorResponse(c, http.StatusBadRequest, "Failed to create audit log", err)
		return
	}

	utils.SuccessResponse(c, http.StatusCreated, "Audit log created successfully", log)
}

