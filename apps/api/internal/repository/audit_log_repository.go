package repository

import (
	"context"
	"encoding/json"
	"fmt"

	"github.com/jackc/pgx/v5/pgxpool"
	"github.com/yourusername/landing-cms/api/internal/domain"
)

type auditLogPgRepository struct {
	db *pgxpool.Pool
}

// NewAuditLogRepository creates a new PostgreSQL-backed audit log repository.
func NewAuditLogRepository(db *pgxpool.Pool) domain.AuditLogRepository {
	return &auditLogPgRepository{db: db}
}

func (r *auditLogPgRepository) Create(ctx context.Context, log *domain.AuditLog) error {
	query := `
		INSERT INTO audit_logs (id, user_id, action, resource, resource_id, old_data, new_data, ip_address, user_agent, created_at)
		VALUES ($1, $2, $3, $4, $5, $6, $7, $8, $9, $10)
	`
	_, err := r.db.Exec(ctx, query,
		log.ID, log.UserID, log.Action, log.Resource, log.ResourceID,
		log.OldData, log.NewData, log.IPAddress, log.UserAgent, log.CreatedAt,
	)
	if err != nil {
		return fmt.Errorf("auditLogPgRepository.Create: %w", err)
	}
	return nil
}

func (r *auditLogPgRepository) FindAll(ctx context.Context, filter domain.AuditLogFilter) ([]*domain.AuditLog, int, error) {
	args := []interface{}{}
	argIdx := 1
	where := "WHERE 1=1"

	if filter.UserID != "" {
		where += fmt.Sprintf(" AND user_id = $%d", argIdx)
		args = append(args, filter.UserID)
		argIdx++
	}

	if filter.Resource != "" {
		where += fmt.Sprintf(" AND resource ILIKE $%d", argIdx)
		args = append(args, "%"+filter.Resource+"%")
		argIdx++
	}

	if filter.ResourceID != "" {
		where += fmt.Sprintf(" AND resource_id = $%d", argIdx)
		args = append(args, filter.ResourceID)
		argIdx++
	}

	if filter.Action != "" {
		where += fmt.Sprintf(" AND action ILIKE $%d", argIdx)
		args = append(args, "%"+filter.Action+"%")
		argIdx++
	}

	// Count
	countQuery := fmt.Sprintf("SELECT COUNT(*) FROM audit_logs %s", where)
	var total int
	if err := r.db.QueryRow(ctx, countQuery, args...).Scan(&total); err != nil {
		return nil, 0, fmt.Errorf("auditLogPgRepository.FindAll count: %w", err)
	}

	// Paginate
	offset := (filter.Page - 1) * filter.PerPage
	args = append(args, filter.PerPage, offset)
	query := fmt.Sprintf(`
		SELECT id, user_id, action, resource, resource_id, old_data, new_data, ip_address, user_agent, created_at
		FROM audit_logs %s
		ORDER BY created_at DESC
		LIMIT $%d OFFSET $%d
	`, where, argIdx, argIdx+1)

	rows, err := r.db.Query(ctx, query, args...)
	if err != nil {
		return nil, 0, fmt.Errorf("auditLogPgRepository.FindAll: %w", err)
	}
	defer rows.Close()

	var logs []*domain.AuditLog
	for rows.Next() {
		log := &domain.AuditLog{}
		var oldData, newData []byte
		if err := rows.Scan(
			&log.ID, &log.UserID, &log.Action, &log.Resource, &log.ResourceID,
			&oldData, &newData, &log.IPAddress, &log.UserAgent, &log.CreatedAt,
		); err != nil {
			return nil, 0, fmt.Errorf("auditLogPgRepository.FindAll scan: %w", err)
		}
		if oldData != nil {
			log.OldData = json.RawMessage(oldData)
		}
		if newData != nil {
			log.NewData = json.RawMessage(newData)
		}
		logs = append(logs, log)
	}

	return logs, total, nil
}
