package repository

import (
	"context"
	"errors"
	"fmt"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"
	"github.com/yourusername/landing-cms/api/internal/domain"
)

type menuPgRepository struct {
	db *pgxpool.Pool
}

// NewMenuRepository creates a new PostgreSQL-backed menu repository.
func NewMenuRepository(db *pgxpool.Pool) domain.MenuRepository {
	return &menuPgRepository{db: db}
}

func (r *menuPgRepository) FindByID(ctx context.Context, id string) (*domain.Menu, error) {
	query := `
		SELECT id, site_id, name, location, is_active, created_at, updated_at
		FROM menus
		WHERE id = $1
	`
	menu := &domain.Menu{}
	err := r.db.QueryRow(ctx, query, id).Scan(
		&menu.ID, &menu.SiteID, &menu.Name, &menu.Location,
		&menu.IsActive, &menu.CreatedAt, &menu.UpdatedAt,
	)
	if err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			return nil, nil
		}
		return nil, fmt.Errorf("menuPgRepository.FindByID: %w", err)
	}

	// Load items
	items, err := r.findItemsByMenuID(ctx, id)
	if err != nil {
		return nil, err
	}
	menu.Items = items

	return menu, nil
}

func (r *menuPgRepository) FindBySiteID(ctx context.Context, siteID string) ([]*domain.Menu, error) {
	query := `
		SELECT id, site_id, name, location, is_active, created_at, updated_at
		FROM menus
		WHERE site_id = $1
		ORDER BY created_at ASC
	`
	rows, err := r.db.Query(ctx, query, siteID)
	if err != nil {
		return nil, fmt.Errorf("menuPgRepository.FindBySiteID: %w", err)
	}
	defer rows.Close()

	var menus []*domain.Menu
	for rows.Next() {
		menu := &domain.Menu{}
		if err := rows.Scan(
			&menu.ID, &menu.SiteID, &menu.Name, &menu.Location,
			&menu.IsActive, &menu.CreatedAt, &menu.UpdatedAt,
		); err != nil {
			return nil, fmt.Errorf("menuPgRepository.FindBySiteID scan: %w", err)
		}
		menus = append(menus, menu)
	}

	// Load items for each menu
	for _, menu := range menus {
		items, err := r.findItemsByMenuID(ctx, menu.ID)
		if err != nil {
			return nil, err
		}
		menu.Items = items
	}

	return menus, nil
}

func (r *menuPgRepository) Create(ctx context.Context, menu *domain.Menu) error {
	query := `
		INSERT INTO menus (id, site_id, name, location, is_active, created_at, updated_at)
		VALUES ($1, $2, $3, $4, $5, $6, $7)
	`
	_, err := r.db.Exec(ctx, query,
		menu.ID, menu.SiteID, menu.Name, menu.Location,
		menu.IsActive, menu.CreatedAt, menu.UpdatedAt,
	)
	if err != nil {
		return fmt.Errorf("menuPgRepository.Create: %w", err)
	}
	return nil
}

func (r *menuPgRepository) Update(ctx context.Context, menu *domain.Menu) error {
	query := `
		UPDATE menus
		SET name = $2, location = $3, is_active = $4, updated_at = $5
		WHERE id = $1
	`
	_, err := r.db.Exec(ctx, query,
		menu.ID, menu.Name, menu.Location, menu.IsActive, menu.UpdatedAt,
	)
	if err != nil {
		return fmt.Errorf("menuPgRepository.Update: %w", err)
	}
	return nil
}

func (r *menuPgRepository) Delete(ctx context.Context, id string) error {
	query := `DELETE FROM menus WHERE id = $1`
	_, err := r.db.Exec(ctx, query, id)
	if err != nil {
		return fmt.Errorf("menuPgRepository.Delete: %w", err)
	}
	return nil
}

func (r *menuPgRepository) findItemsByMenuID(ctx context.Context, menuID string) ([]*domain.MenuItem, error) {
	query := `
		SELECT id, menu_id, parent_id, label, url, target, icon_name, sort_order, is_active, created_at, updated_at
		FROM menu_items
		WHERE menu_id = $1
		ORDER BY sort_order ASC, created_at ASC
	`
	rows, err := r.db.Query(ctx, query, menuID)
	if err != nil {
		return nil, fmt.Errorf("menuPgRepository.findItemsByMenuID: %w", err)
	}
	defer rows.Close()

	var items []*domain.MenuItem
	for rows.Next() {
		item := &domain.MenuItem{}
		if err := rows.Scan(
			&item.ID, &item.MenuID, &item.ParentID, &item.Label,
			&item.URL, &item.Target, &item.IconName,
			&item.SortOrder, &item.IsActive, &item.CreatedAt, &item.UpdatedAt,
		); err != nil {
			return nil, fmt.Errorf("menuPgRepository.findItemsByMenuID scan: %w", err)
		}
		items = append(items, item)
	}

	return items, nil
}
