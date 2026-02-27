package service

import (
	"context"
	"fmt"

	"github.com/yourusername/landing-cms/api/internal/domain"
	"github.com/yourusername/landing-cms/api/internal/util"
	"go.uber.org/zap"
)

type auditLogService struct {
	auditLogRepo domain.AuditLogRepository
	logger       *zap.Logger
}

// NewAuditLogService creates a new audit log service.
func NewAuditLogService(
	auditLogRepo domain.AuditLogRepository,
	logger *zap.Logger,
) domain.AuditLogService {
	return &auditLogService{
		auditLogRepo: auditLogRepo,
		logger:       logger,
	}
}

func (s *auditLogService) Log(ctx context.Context, log *domain.AuditLog) error {
	if log.ID == "" {
		log.ID = util.NewID()
	}

	if err := s.auditLogRepo.Create(ctx, log); err != nil {
		// Don't fail the main operation if audit logging fails
		s.logger.Warn("failed to create audit log",
			zap.String("action", log.Action),
			zap.String("resource", log.Resource),
			zap.Error(err),
		)
		return nil
	}

	return nil
}

func (s *auditLogService) List(ctx context.Context, filter domain.AuditLogFilter) ([]*domain.AuditLog, int, error) {
	logs, total, err := s.auditLogRepo.FindAll(ctx, filter)
	if err != nil {
		return nil, 0, fmt.Errorf("auditLogService.List: %w", err)
	}
	return logs, total, nil
}
