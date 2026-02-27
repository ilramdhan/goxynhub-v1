package handler

import (
	"net/http"
	"strconv"

	"github.com/gin-gonic/gin"
	"github.com/yourusername/landing-cms/api/internal/domain"
	"github.com/yourusername/landing-cms/api/internal/util"
	"go.uber.org/zap"
)

// AuditLogHandler handles audit log endpoints.
type AuditLogHandler struct {
	auditLogService domain.AuditLogService
	logger          *zap.Logger
}

// NewAuditLogHandler creates a new AuditLogHandler.
func NewAuditLogHandler(auditLogService domain.AuditLogService, logger *zap.Logger) *AuditLogHandler {
	return &AuditLogHandler{
		auditLogService: auditLogService,
		logger:          logger,
	}
}

// ListAuditLogs godoc
// GET /api/v1/admin/audit-logs
func (h *AuditLogHandler) ListAuditLogs(c *gin.Context) {
	page, _ := strconv.Atoi(c.DefaultQuery("page", "1"))
	perPage, _ := strconv.Atoi(c.DefaultQuery("per_page", "50"))

	if page < 1 {
		page = 1
	}
	if perPage < 1 || perPage > 200 {
		perPage = 50
	}

	filter := domain.AuditLogFilter{
		Page:       page,
		PerPage:    perPage,
		UserID:     c.Query("user_id"),
		Resource:   c.Query("resource"),
		ResourceID: c.Query("resource_id"),
		Action:     c.Query("action"),
	}

	logs, total, err := h.auditLogService.List(c.Request.Context(), filter)
	if err != nil {
		h.logger.Error("list audit logs", zap.Error(err))
		util.RespondInternalError(c)
		return
	}

	util.RespondList(c, logs, page, perPage, total)
}

// GetAuditLog godoc
// GET /api/v1/admin/audit-logs/:id
func (h *AuditLogHandler) GetAuditLog(c *gin.Context) {
	// For now, just return not implemented — audit logs are typically list-only
	util.RespondSuccess(c, http.StatusOK, nil)
}
