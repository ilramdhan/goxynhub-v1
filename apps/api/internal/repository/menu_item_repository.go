package repository

import (
	"context"
	"fmt"

	"github.com/jackc/pgx/v5/pgxpool"
	"github.com/yourusername/landing-cms/api/internal/domain"
)

type menuItemPgRepository struct {
	db *pgxpool.Pool
}

// NewMenuItemRepository creates a new PostgreSQL-backed menu item repository.
func NewMenuItemRepository(db *pgxpool.Pool) domain.MenuItemRepository {
	return &menuItemPgRepository{db: db}
}

func (r *menuItemPgRepository) FindByMenuID(ctx context.Context, menuID string) ([]*domain.MenuItem, error) {
	query := `
		SELECT id, menu_id, parent_id, label, url, target, icon_name, sort_order, is_active, created_at, updated_at
		FROM menu_items
		WHERE menu_id = $1
		ORDER BY sort_order ASC, created_at ASC
	`
	rows, err := r.db.Query(ctx, query, menuID)
	if err != nil {
		return nil, fmt.Errorf("menuItemPgRepository.FindByMenuID: %w", err)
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
			return nil, fmt.Errorf("menuItemPgRepository.FindByMenuID scan: %w", err)
		}
		items = append(items, item)
	}

	return items, nil
}

func (r *menuItemPgRepository) Create(ctx context.Context, item *domain.MenuItem) error {
	query := `
		INSERT INTO menu_items (id, menu_id, parent_id, label, url, target, icon_name, sort_order, is_active, created_at, updated_at)
		VALUES ($1, $2, $3, $4, $5, $6, $7, $8, $9, $10, $11)
	`
	_, err := r.db.Exec(ctx, query,
		item.ID, item.MenuID, item.ParentID, item.Label,
		item.URL, item.Target, item.IconName,
		item.SortOrder, item.IsActive, item.CreatedAt, item.UpdatedAt,
	)
	if err != nil {
		return fmt.Errorf("menuItemPgRepository.Create: %w", err)
	}
	return nil
}

func (r *menuItemPgRepository) Update(ctx context.Context, item *domain.MenuItem) error {
	query := `
		UPDATE menu_items
		SET parent_id = $2, label = $3, url = $4, target = $5,
		    icon_name = $6, sort_order = $7, is_active = $8, updated_at = $9
		WHERE id = $1
	`
	_, err := r.db.Exec(ctx, query,
		item.ID, item.ParentID, item.Label, item.URL, item.Target,
		item.IconName, item.SortOrder, item.IsActive, item.UpdatedAt,
	)
	if err != nil {
		return fmt.Errorf("menuItemPgRepository.Update: %w", err)
	}
	return nil
}

func (r *menuItemPgRepository) Delete(ctx context.Context, id string) error {
	query := `DELETE FROM menu_items WHERE id = $1`
	_, err := r.db.Exec(ctx, query, id)
	if err != nil {
		return fmt.Errorf("menuItemPgRepository.Delete: %w", err)
	}
	return nil
}
