package routes

import (
	"sp-shop-be/controllers"

	"github.com/gin-gonic/gin"
)

// SetupAuditLogRoutes sets up all audit log routes
func SetupAuditLogRoutes(router *gin.RouterGroup) {
	auditLogController := controllers.NewAuditLogController()

	auditLogGroup := router.Group("/audit-logs")
	{
		auditLogGroup.GET("", auditLogController.GetAllAuditLogs)      // Supports ?entity_type=X&entity_id=Y, ?user_id=Z, ?action=A
		auditLogGroup.GET("/:id", auditLogController.GetAuditLogByID)
		auditLogGroup.POST("", auditLogController.CreateAuditLog)      // Create audit log entry
	}
}

