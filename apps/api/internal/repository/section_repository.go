package repository

import (
	"context"
	"errors"
	"fmt"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"
	"github.com/yourusername/landing-cms/api/internal/domain"
)

type sectionPgRepository struct {
	db *pgxpool.Pool
}

// NewSectionRepository creates a new PostgreSQL-backed section repository.
func NewSectionRepository(db *pgxpool.Pool) domain.SectionRepository {
	return &sectionPgRepository{db: db}
}

func (r *sectionPgRepository) FindByID(ctx context.Context, id string) (*domain.Section, error) {
	query := `
		SELECT id, site_id, type, title, subtitle, content, image_url, video_url,
		       background_color, background_image, text_color, is_visible, sort_order, settings,
		       created_at, updated_at, deleted_at
		FROM sections
		WHERE id = $1 AND deleted_at IS NULL
	`
	s := &domain.Section{}
	err := r.db.QueryRow(ctx, query, id).Scan(
		&s.ID, &s.SiteID, &s.Type, &s.Title, &s.Subtitle, &s.Content,
		&s.ImageURL, &s.VideoURL, &s.BackgroundColor, &s.BackgroundImage,
		&s.TextColor, &s.IsVisible, &s.SortOrder, &s.Settings,
		&s.CreatedAt, &s.UpdatedAt, &s.DeletedAt,
	)
	if err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			return nil, nil
		}
		return nil, fmt.Errorf("sectionPgRepository.FindByID: %w", err)
	}
	return s, nil
}

func (r *sectionPgRepository) FindBySiteID(ctx context.Context, filter domain.SectionFilter) ([]*domain.Section, error) {
	args := []interface{}{filter.SiteID}
	argIdx := 2
	where := "WHERE site_id = $1 AND deleted_at IS NULL"

	if filter.Type != nil {
		where += fmt.Sprintf(" AND type = $%d", argIdx)
		args = append(args, *filter.Type)
		argIdx++
	}

	if filter.IsVisible != nil {
		where += fmt.Sprintf(" AND is_visible = $%d", argIdx)
		args = append(args, *filter.IsVisible)
	}

	query := fmt.Sprintf(`
		SELECT id, site_id, type, title, subtitle, content, image_url, video_url,
		       background_color, background_image, text_color, is_visible, sort_order, settings,
		       created_at, updated_at, deleted_at
		FROM sections %s
		ORDER BY sort_order ASC, created_at ASC
	`, where)

	rows, err := r.db.Query(ctx, query, args...)
	if err != nil {
		return nil, fmt.Errorf("sectionPgRepository.FindBySiteID: %w", err)
	}
	defer rows.Close()

	var sections []*domain.Section
	for rows.Next() {
		s := &domain.Section{}
		if err := rows.Scan(
			&s.ID, &s.SiteID, &s.Type, &s.Title, &s.Subtitle, &s.Content,
			&s.ImageURL, &s.VideoURL, &s.BackgroundColor, &s.BackgroundImage,
			&s.TextColor, &s.IsVisible, &s.SortOrder, &s.Settings,
			&s.CreatedAt, &s.UpdatedAt, &s.DeletedAt,
		); err != nil {
			return nil, fmt.Errorf("sectionPgRepository.FindBySiteID scan: %w", err)
		}
		sections = append(sections, s)
	}

	return sections, nil
}

func (r *sectionPgRepository) Create(ctx context.Context, s *domain.Section) error {
	query := `
		INSERT INTO sections (id, site_id, type, title, subtitle, content, image_url, video_url,
		                      background_color, background_image, text_color, is_visible, sort_order, settings,
		                      created_at, updated_at)
		VALUES ($1, $2, $3, $4, $5, $6, $7, $8, $9, $10, $11, $12, $13, $14, $15, $16)
	`
	_, err := r.db.Exec(ctx, query,
		s.ID, s.SiteID, s.Type, s.Title, s.Subtitle, s.Content,
		s.ImageURL, s.VideoURL, s.BackgroundColor, s.BackgroundImage,
		s.TextColor, s.IsVisible, s.SortOrder, s.Settings,
		s.CreatedAt, s.UpdatedAt,
	)
	if err != nil {
		return fmt.Errorf("sectionPgRepository.Create: %w", err)
	}
	return nil
}

func (r *sectionPgRepository) Update(ctx context.Context, s *domain.Section) error {
	query := `
		UPDATE sections
		SET type = $2, title = $3, subtitle = $4, content = $5, image_url = $6, video_url = $7,
		    background_color = $8, background_image = $9, text_color = $10,
		    is_visible = $11, sort_order = $12, settings = $13, updated_at = $14
		WHERE id = $1 AND deleted_at IS NULL
	`
	_, err := r.db.Exec(ctx, query,
		s.ID, s.Type, s.Title, s.Subtitle, s.Content,
		s.ImageURL, s.VideoURL, s.BackgroundColor, s.BackgroundImage,
		s.TextColor, s.IsVisible, s.SortOrder, s.Settings, s.UpdatedAt,
	)
	if err != nil {
		return fmt.Errorf("sectionPgRepository.Update: %w", err)
	}
	return nil
}

func (r *sectionPgRepository) Delete(ctx context.Context, id string) error {
	query := `UPDATE sections SET deleted_at = NOW() WHERE id = $1 AND deleted_at IS NULL`
	_, err := r.db.Exec(ctx, query, id)
	if err != nil {
		return fmt.Errorf("sectionPgRepository.Delete: %w", err)
	}
	return nil
}

func (r *sectionPgRepository) Reorder(ctx context.Context, siteID string, ids []string) error {
	tx, err := r.db.Begin(ctx)
	if err != nil {
		return fmt.Errorf("sectionPgRepository.Reorder begin tx: %w", err)
	}
	defer tx.Rollback(ctx)

	for i, id := range ids {
		_, err := tx.Exec(ctx,
			`UPDATE sections SET sort_order = $1, updated_at = NOW() WHERE id = $2 AND site_id = $3 AND deleted_at IS NULL`,
			i+1, id, siteID,
		)
		if err != nil {
			return fmt.Errorf("sectionPgRepository.Reorder update: %w", err)
		}
	}

	if err := tx.Commit(ctx); err != nil {
		return fmt.Errorf("sectionPgRepository.Reorder commit: %w", err)
	}
	return nil
}

// --- Section Item Repository ---

type sectionItemPgRepository struct {
	db *pgxpool.Pool
}

// NewSectionItemRepository creates a new PostgreSQL-backed section item repository.
func NewSectionItemRepository(db *pgxpool.Pool) domain.SectionItemRepository {
	return &sectionItemPgRepository{db: db}
}

func (r *sectionItemPgRepository) FindByID(ctx context.Context, id string) (*domain.SectionItem, error) {
	query := `
		SELECT id, section_id, title, subtitle, description, image_url, icon_name,
		       link_url, link_text, badge_text, author_name, author_title, author_image,
		       rating, price, price_period, is_highlighted, is_visible, sort_order, extra_data,
		       created_at, updated_at, deleted_at
		FROM section_items
		WHERE id = $1 AND deleted_at IS NULL
	`
	item := &domain.SectionItem{}
	err := r.db.QueryRow(ctx, query, id).Scan(
		&item.ID, &item.SectionID, &item.Title, &item.Subtitle, &item.Description,
		&item.ImageURL, &item.IconName, &item.LinkURL, &item.LinkText, &item.BadgeText,
		&item.AuthorName, &item.AuthorTitle, &item.AuthorImage,
		&item.Rating, &item.Price, &item.PricePeriod,
		&item.IsHighlighted, &item.IsVisible, &item.SortOrder, &item.ExtraData,
		&item.CreatedAt, &item.UpdatedAt, &item.DeletedAt,
	)
	if err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			return nil, nil
		}
		return nil, fmt.Errorf("sectionItemPgRepository.FindByID: %w", err)
	}
	return item, nil
}

func (r *sectionItemPgRepository) FindBySectionID(ctx context.Context, sectionID string) ([]*domain.SectionItem, error) {
	query := `
		SELECT id, section_id, title, subtitle, description, image_url, icon_name,
		       link_url, link_text, badge_text, author_name, author_title, author_image,
		       rating, price, price_period, is_highlighted, is_visible, sort_order, extra_data,
		       created_at, updated_at, deleted_at
		FROM section_items
		WHERE section_id = $1 AND deleted_at IS NULL
		ORDER BY sort_order ASC, created_at ASC
	`
	rows, err := r.db.Query(ctx, query, sectionID)
	if err != nil {
		return nil, fmt.Errorf("sectionItemPgRepository.FindBySectionID: %w", err)
	}
	defer rows.Close()

	var items []*domain.SectionItem
	for rows.Next() {
		item := &domain.SectionItem{}
		if err := rows.Scan(
			&item.ID, &item.SectionID, &item.Title, &item.Subtitle, &item.Description,
			&item.ImageURL, &item.IconName, &item.LinkURL, &item.LinkText, &item.BadgeText,
			&item.AuthorName, &item.AuthorTitle, &item.AuthorImage,
			&item.Rating, &item.Price, &item.PricePeriod,
			&item.IsHighlighted, &item.IsVisible, &item.SortOrder, &item.ExtraData,
			&item.CreatedAt, &item.UpdatedAt, &item.DeletedAt,
		); err != nil {
			return nil, fmt.Errorf("sectionItemPgRepository.FindBySectionID scan: %w", err)
		}
		items = append(items, item)
	}

	return items, nil
}

func (r *sectionItemPgRepository) Create(ctx context.Context, item *domain.SectionItem) error {
	query := `
		INSERT INTO section_items (
			id, section_id, title, subtitle, description, image_url, icon_name,
			link_url, link_text, badge_text, author_name, author_title, author_image,
			rating, price, price_period, is_highlighted, is_visible, sort_order, extra_data,
			created_at, updated_at
		) VALUES ($1,$2,$3,$4,$5,$6,$7,$8,$9,$10,$11,$12,$13,$14,$15,$16,$17,$18,$19,$20,$21,$22)
	`
	_, err := r.db.Exec(ctx, query,
		item.ID, item.SectionID, item.Title, item.Subtitle, item.Description,
		item.ImageURL, item.IconName, item.LinkURL, item.LinkText, item.BadgeText,
		item.AuthorName, item.AuthorTitle, item.AuthorImage,
		item.Rating, item.Price, item.PricePeriod,
		item.IsHighlighted, item.IsVisible, item.SortOrder, item.ExtraData,
		item.CreatedAt, item.UpdatedAt,
	)
	if err != nil {
		return fmt.Errorf("sectionItemPgRepository.Create: %w", err)
	}
	return nil
}

func (r *sectionItemPgRepository) Update(ctx context.Context, item *domain.SectionItem) error {
	query := `
		UPDATE section_items
		SET title=$2, subtitle=$3, description=$4, image_url=$5, icon_name=$6,
		    link_url=$7, link_text=$8, badge_text=$9, author_name=$10, author_title=$11, author_image=$12,
		    rating=$13, price=$14, price_period=$15, is_highlighted=$16, is_visible=$17,
		    sort_order=$18, extra_data=$19, updated_at=$20
		WHERE id = $1 AND deleted_at IS NULL
	`
	_, err := r.db.Exec(ctx, query,
		item.ID, item.Title, item.Subtitle, item.Description,
		item.ImageURL, item.IconName, item.LinkURL, item.LinkText, item.BadgeText,
		item.AuthorName, item.AuthorTitle, item.AuthorImage,
		item.Rating, item.Price, item.PricePeriod,
		item.IsHighlighted, item.IsVisible, item.SortOrder, item.ExtraData, item.UpdatedAt,
	)
	if err != nil {
		return fmt.Errorf("sectionItemPgRepository.Update: %w", err)
	}
	return nil
}

func (r *sectionItemPgRepository) Delete(ctx context.Context, id string) error {
	query := `UPDATE section_items SET deleted_at = NOW() WHERE id = $1 AND deleted_at IS NULL`
	_, err := r.db.Exec(ctx, query, id)
	if err != nil {
		return fmt.Errorf("sectionItemPgRepository.Delete: %w", err)
	}
	return nil
}

func (r *sectionItemPgRepository) Reorder(ctx context.Context, sectionID string, ids []string) error {
	tx, err := r.db.Begin(ctx)
	if err != nil {
		return fmt.Errorf("sectionItemPgRepository.Reorder begin tx: %w", err)
	}
	defer tx.Rollback(ctx)

	for i, id := range ids {
		_, err := tx.Exec(ctx,
			`UPDATE section_items SET sort_order = $1, updated_at = NOW() WHERE id = $2 AND section_id = $3 AND deleted_at IS NULL`,
			i+1, id, sectionID,
		)
		if err != nil {
			return fmt.Errorf("sectionItemPgRepository.Reorder update: %w", err)
		}
	}

	if err := tx.Commit(ctx); err != nil {
		return fmt.Errorf("sectionItemPgRepository.Reorder commit: %w", err)
	}
	return nil
}
