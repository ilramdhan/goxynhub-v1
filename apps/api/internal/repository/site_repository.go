package repository

import (
	"context"
	"errors"
	"fmt"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"
	"github.com/yourusername/landing-cms/api/internal/domain"
)

type sitePgRepository struct {
	db *pgxpool.Pool
}

// NewSiteRepository creates a new PostgreSQL-backed site repository.
func NewSiteRepository(db *pgxpool.Pool) domain.SiteRepository {
	return &sitePgRepository{db: db}
}

func (r *sitePgRepository) FindByID(ctx context.Context, id string) (*domain.Site, error) {
	query := `
		SELECT id, slug, name, description, is_active, created_by, created_at, updated_at, deleted_at
		FROM sites
		WHERE id = $1 AND deleted_at IS NULL
	`
	site := &domain.Site{}
	err := r.db.QueryRow(ctx, query, id).Scan(
		&site.ID, &site.Slug, &site.Name, &site.Description,
		&site.IsActive, &site.CreatedBy, &site.CreatedAt, &site.UpdatedAt, &site.DeletedAt,
	)
	if err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			return nil, nil
		}
		return nil, fmt.Errorf("sitePgRepository.FindByID: %w", err)
	}
	return site, nil
}

func (r *sitePgRepository) FindBySlug(ctx context.Context, slug string) (*domain.Site, error) {
	query := `
		SELECT id, slug, name, description, is_active, created_by, created_at, updated_at, deleted_at
		FROM sites
		WHERE slug = $1 AND deleted_at IS NULL
	`
	site := &domain.Site{}
	err := r.db.QueryRow(ctx, query, slug).Scan(
		&site.ID, &site.Slug, &site.Name, &site.Description,
		&site.IsActive, &site.CreatedBy, &site.CreatedAt, &site.UpdatedAt, &site.DeletedAt,
	)
	if err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			return nil, nil
		}
		return nil, fmt.Errorf("sitePgRepository.FindBySlug: %w", err)
	}
	return site, nil
}

func (r *sitePgRepository) FindAll(ctx context.Context, filter domain.SiteFilter) ([]*domain.Site, int, error) {
	args := []interface{}{}
	argIdx := 1
	where := "WHERE deleted_at IS NULL"

	if filter.Search != "" {
		where += fmt.Sprintf(" AND (name ILIKE $%d OR slug ILIKE $%d)", argIdx, argIdx+1)
		search := "%" + filter.Search + "%"
		args = append(args, search, search)
		argIdx += 2
	}

	if filter.IsActive != nil {
		where += fmt.Sprintf(" AND is_active = $%d", argIdx)
		args = append(args, *filter.IsActive)
		argIdx++
	}

	// Count
	countQuery := fmt.Sprintf("SELECT COUNT(*) FROM sites %s", where)
	var total int
	if err := r.db.QueryRow(ctx, countQuery, args...).Scan(&total); err != nil {
		return nil, 0, fmt.Errorf("sitePgRepository.FindAll count: %w", err)
	}

	// Paginate
	offset := (filter.Page - 1) * filter.PerPage
	args = append(args, filter.PerPage, offset)
	query := fmt.Sprintf(`
		SELECT id, slug, name, description, is_active, created_by, created_at, updated_at, deleted_at
		FROM sites %s
		ORDER BY created_at DESC
		LIMIT $%d OFFSET $%d
	`, where, argIdx, argIdx+1)

	rows, err := r.db.Query(ctx, query, args...)
	if err != nil {
		return nil, 0, fmt.Errorf("sitePgRepository.FindAll: %w", err)
	}
	defer rows.Close()

	var sites []*domain.Site
	for rows.Next() {
		site := &domain.Site{}
		if err := rows.Scan(
			&site.ID, &site.Slug, &site.Name, &site.Description,
			&site.IsActive, &site.CreatedBy, &site.CreatedAt, &site.UpdatedAt, &site.DeletedAt,
		); err != nil {
			return nil, 0, fmt.Errorf("sitePgRepository.FindAll scan: %w", err)
		}
		sites = append(sites, site)
	}

	return sites, total, nil
}

func (r *sitePgRepository) Create(ctx context.Context, site *domain.Site) error {
	query := `
		INSERT INTO sites (id, slug, name, description, is_active, created_by, created_at, updated_at)
		VALUES ($1, $2, $3, $4, $5, $6, $7, $8)
	`
	_, err := r.db.Exec(ctx, query,
		site.ID, site.Slug, site.Name, site.Description,
		site.IsActive, site.CreatedBy, site.CreatedAt, site.UpdatedAt,
	)
	if err != nil {
		return fmt.Errorf("sitePgRepository.Create: %w", err)
	}
	return nil
}

func (r *sitePgRepository) Update(ctx context.Context, site *domain.Site) error {
	query := `
		UPDATE sites
		SET slug = $2, name = $3, description = $4, is_active = $5, updated_at = $6
		WHERE id = $1 AND deleted_at IS NULL
	`
	_, err := r.db.Exec(ctx, query,
		site.ID, site.Slug, site.Name, site.Description,
		site.IsActive, site.UpdatedAt,
	)
	if err != nil {
		return fmt.Errorf("sitePgRepository.Update: %w", err)
	}
	return nil
}

func (r *sitePgRepository) Delete(ctx context.Context, id string) error {
	query := `UPDATE sites SET deleted_at = NOW() WHERE id = $1 AND deleted_at IS NULL`
	_, err := r.db.Exec(ctx, query, id)
	if err != nil {
		return fmt.Errorf("sitePgRepository.Delete: %w", err)
	}
	return nil
}

// --- Site Settings Repository ---

type siteSettingsPgRepository struct {
	db *pgxpool.Pool
}

// NewSiteSettingsRepository creates a new PostgreSQL-backed site settings repository.
func NewSiteSettingsRepository(db *pgxpool.Pool) domain.SiteSettingsRepository {
	return &siteSettingsPgRepository{db: db}
}

func (r *siteSettingsPgRepository) FindBySiteID(ctx context.Context, siteID string) (*domain.SiteSettings, error) {
	query := `
		SELECT id, site_id,
		       meta_title, meta_description, meta_keywords, canonical_url,
		       og_title, og_description, og_image, og_type, og_site_name, og_locale,
		       twitter_card, twitter_site, twitter_creator, twitter_title, twitter_description, twitter_image,
		       favicon_url, apple_touch_icon,
		       google_analytics_id, google_tag_manager_id, facebook_pixel_id,
		       logo_url, logo_dark_url, primary_color, secondary_color, font_family,
		       custom_head_html, custom_body_html, extra_meta,
		       created_at, updated_at
		FROM site_settings
		WHERE site_id = $1
	`
	s := &domain.SiteSettings{}
	err := r.db.QueryRow(ctx, query, siteID).Scan(
		&s.ID, &s.SiteID,
		&s.MetaTitle, &s.MetaDescription, &s.MetaKeywords, &s.CanonicalURL,
		&s.OGTitle, &s.OGDescription, &s.OGImage, &s.OGType, &s.OGSiteName, &s.OGLocale,
		&s.TwitterCard, &s.TwitterSite, &s.TwitterCreator, &s.TwitterTitle, &s.TwitterDescription, &s.TwitterImage,
		&s.FaviconURL, &s.AppleTouchIcon,
		&s.GoogleAnalyticsID, &s.GoogleTagManagerID, &s.FacebookPixelID,
		&s.LogoURL, &s.LogoDarkURL, &s.PrimaryColor, &s.SecondaryColor, &s.FontFamily,
		&s.CustomHeadHTML, &s.CustomBodyHTML, &s.ExtraMeta,
		&s.CreatedAt, &s.UpdatedAt,
	)
	if err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			return nil, nil
		}
		return nil, fmt.Errorf("siteSettingsPgRepository.FindBySiteID: %w", err)
	}
	return s, nil
}

func (r *siteSettingsPgRepository) Upsert(ctx context.Context, s *domain.SiteSettings) error {
	query := `
		INSERT INTO site_settings (
			id, site_id,
			meta_title, meta_description, meta_keywords, canonical_url,
			og_title, og_description, og_image, og_type, og_site_name, og_locale,
			twitter_card, twitter_site, twitter_creator, twitter_title, twitter_description, twitter_image,
			favicon_url, apple_touch_icon,
			google_analytics_id, google_tag_manager_id, facebook_pixel_id,
			logo_url, logo_dark_url, primary_color, secondary_color, font_family,
			custom_head_html, custom_body_html, extra_meta,
			created_at, updated_at
		) VALUES (
			$1, $2, $3, $4, $5, $6, $7, $8, $9, $10, $11, $12,
			$13, $14, $15, $16, $17, $18, $19, $20, $21, $22, $23,
			$24, $25, $26, $27, $28, $29, $30, $31, $32, $33
		)
		ON CONFLICT (site_id) DO UPDATE SET
			meta_title = EXCLUDED.meta_title,
			meta_description = EXCLUDED.meta_description,
			meta_keywords = EXCLUDED.meta_keywords,
			canonical_url = EXCLUDED.canonical_url,
			og_title = EXCLUDED.og_title,
			og_description = EXCLUDED.og_description,
			og_image = EXCLUDED.og_image,
			og_type = EXCLUDED.og_type,
			og_site_name = EXCLUDED.og_site_name,
			og_locale = EXCLUDED.og_locale,
			twitter_card = EXCLUDED.twitter_card,
			twitter_site = EXCLUDED.twitter_site,
			twitter_creator = EXCLUDED.twitter_creator,
			twitter_title = EXCLUDED.twitter_title,
			twitter_description = EXCLUDED.twitter_description,
			twitter_image = EXCLUDED.twitter_image,
			favicon_url = EXCLUDED.favicon_url,
			apple_touch_icon = EXCLUDED.apple_touch_icon,
			google_analytics_id = EXCLUDED.google_analytics_id,
			google_tag_manager_id = EXCLUDED.google_tag_manager_id,
			facebook_pixel_id = EXCLUDED.facebook_pixel_id,
			logo_url = EXCLUDED.logo_url,
			logo_dark_url = EXCLUDED.logo_dark_url,
			primary_color = EXCLUDED.primary_color,
			secondary_color = EXCLUDED.secondary_color,
			font_family = EXCLUDED.font_family,
			custom_head_html = EXCLUDED.custom_head_html,
			custom_body_html = EXCLUDED.custom_body_html,
			extra_meta = EXCLUDED.extra_meta,
			updated_at = EXCLUDED.updated_at
	`
	_, err := r.db.Exec(ctx, query,
		s.ID, s.SiteID,
		s.MetaTitle, s.MetaDescription, s.MetaKeywords, s.CanonicalURL,
		s.OGTitle, s.OGDescription, s.OGImage, s.OGType, s.OGSiteName, s.OGLocale,
		s.TwitterCard, s.TwitterSite, s.TwitterCreator, s.TwitterTitle, s.TwitterDescription, s.TwitterImage,
		s.FaviconURL, s.AppleTouchIcon,
		s.GoogleAnalyticsID, s.GoogleTagManagerID, s.FacebookPixelID,
		s.LogoURL, s.LogoDarkURL, s.PrimaryColor, s.SecondaryColor, s.FontFamily,
		s.CustomHeadHTML, s.CustomBodyHTML, s.ExtraMeta,
		s.CreatedAt, s.UpdatedAt,
	)
	if err != nil {
		return fmt.Errorf("siteSettingsPgRepository.Upsert: %w", err)
	}
	return nil
}
