package repository

import (
	"context"
	"errors"
	"fmt"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"
	"github.com/yourusername/landing-cms/api/internal/domain"
)

type mediaPgRepository struct {
	db *pgxpool.Pool
}

// NewMediaRepository creates a new PostgreSQL-backed media repository.
func NewMediaRepository(db *pgxpool.Pool) domain.MediaRepository {
	return &mediaPgRepository{db: db}
}

func (r *mediaPgRepository) FindByID(ctx context.Context, id string) (*domain.Media, error) {
	query := `
		SELECT id, uploaded_by, file_name, file_size, mime_type, url, storage_path, alt_text, width, height, created_at
		FROM media
		WHERE id = $1 AND deleted_at IS NULL
	`
	m := &domain.Media{}
	err := r.db.QueryRow(ctx, query, id).Scan(
		&m.ID, &m.UploadedBy, &m.FileName, &m.FileSize, &m.MimeType,
		&m.URL, &m.StoragePath, &m.AltText, &m.Width, &m.Height, &m.CreatedAt,
	)
	if err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			return nil, nil
		}
		return nil, fmt.Errorf("mediaPgRepository.FindByID: %w", err)
	}
	return m, nil
}

func (r *mediaPgRepository) FindAll(ctx context.Context, page, perPage int) ([]*domain.Media, int, error) {
	// Count
	var total int
	if err := r.db.QueryRow(ctx, "SELECT COUNT(*) FROM media WHERE deleted_at IS NULL").Scan(&total); err != nil {
		return nil, 0, fmt.Errorf("mediaPgRepository.FindAll count: %w", err)
	}

	offset := (page - 1) * perPage
	query := `
		SELECT id, uploaded_by, file_name, file_size, mime_type, url, storage_path, alt_text, width, height, created_at
		FROM media
		WHERE deleted_at IS NULL
		ORDER BY created_at DESC
		LIMIT $1 OFFSET $2
	`

	rows, err := r.db.Query(ctx, query, perPage, offset)
	if err != nil {
		return nil, 0, fmt.Errorf("mediaPgRepository.FindAll: %w", err)
	}
	defer rows.Close()

	var media []*domain.Media
	for rows.Next() {
		m := &domain.Media{}
		if err := rows.Scan(
			&m.ID, &m.UploadedBy, &m.FileName, &m.FileSize, &m.MimeType,
			&m.URL, &m.StoragePath, &m.AltText, &m.Width, &m.Height, &m.CreatedAt,
		); err != nil {
			return nil, 0, fmt.Errorf("mediaPgRepository.FindAll scan: %w", err)
		}
		media = append(media, m)
	}

	return media, total, nil
}

func (r *mediaPgRepository) Create(ctx context.Context, media *domain.Media) error {
	query := `
		INSERT INTO media (id, uploaded_by, file_name, file_size, mime_type, url, storage_path, alt_text, width, height, created_at)
		VALUES ($1, $2, $3, $4, $5, $6, $7, $8, $9, $10, $11)
	`
	_, err := r.db.Exec(ctx, query,
		media.ID, media.UploadedBy, media.FileName, media.FileSize, media.MimeType,
		media.URL, media.StoragePath, media.AltText, media.Width, media.Height, media.CreatedAt,
	)
	if err != nil {
		return fmt.Errorf("mediaPgRepository.Create: %w", err)
	}
	return nil
}

func (r *mediaPgRepository) Delete(ctx context.Context, id string) error {
	query := `UPDATE media SET deleted_at = NOW() WHERE id = $1 AND deleted_at IS NULL`
	_, err := r.db.Exec(ctx, query, id)
	if err != nil {
		return fmt.Errorf("mediaPgRepository.Delete: %w", err)
	}
	return nil
}
