package service

import (
	"context"
	"fmt"
	"time"

	"github.com/yourusername/landing-cms/api/internal/domain"
	"github.com/yourusername/landing-cms/api/internal/util"
	"go.uber.org/zap"
)

type menuService struct {
	menuRepo     domain.MenuRepository
	menuItemRepo domain.MenuItemRepository
	logger       *zap.Logger
}

// NewMenuService creates a new menu service.
func NewMenuService(
	menuRepo domain.MenuRepository,
	menuItemRepo domain.MenuItemRepository,
	logger *zap.Logger,
) domain.MenuService {
	return &menuService{
		menuRepo:     menuRepo,
		menuItemRepo: menuItemRepo,
		logger:       logger,
	}
}

func (s *menuService) GetBySiteID(ctx context.Context, siteID string) ([]*domain.Menu, error) {
	menus, err := s.menuRepo.FindBySiteID(ctx, siteID)
	if err != nil {
		return nil, fmt.Errorf("menuService.GetBySiteID: %w", err)
	}

	// Load items for each menu
	for _, menu := range menus {
		items, err := s.menuItemRepo.FindByMenuID(ctx, menu.ID)
		if err != nil {
			return nil, fmt.Errorf("menuService.GetBySiteID: load items: %w", err)
		}
		menu.Items = items
	}

	return menus, nil
}

func (s *menuService) Create(ctx context.Context, siteID string, name, location string) (*domain.Menu, error) {
	now := time.Now()
	menu := &domain.Menu{
		ID:        util.NewID(),
		SiteID:    siteID,
		Name:      name,
		Location:  location,
		IsActive:  true,
		CreatedAt: now,
		UpdatedAt: now,
	}

	if err := s.menuRepo.Create(ctx, menu); err != nil {
		return nil, fmt.Errorf("menuService.Create: %w", err)
	}

	return menu, nil
}

func (s *menuService) Update(ctx context.Context, id string, name, location string, isActive bool) (*domain.Menu, error) {
	menu, err := s.menuRepo.FindByID(ctx, id)
	if err != nil {
		return nil, fmt.Errorf("menuService.Update: find menu: %w", err)
	}
	if menu == nil {
		return nil, fmt.Errorf("menu not found")
	}

	menu.Name = name
	menu.Location = location
	menu.IsActive = isActive
	menu.UpdatedAt = time.Now()

	if err := s.menuRepo.Update(ctx, menu); err != nil {
		return nil, fmt.Errorf("menuService.Update: %w", err)
	}

	return menu, nil
}

func (s *menuService) Delete(ctx context.Context, id string) error {
	menu, err := s.menuRepo.FindByID(ctx, id)
	if err != nil {
		return fmt.Errorf("menuService.Delete: find menu: %w", err)
	}
	if menu == nil {
		return fmt.Errorf("menu not found")
	}

	if err := s.menuRepo.Delete(ctx, id); err != nil {
		return fmt.Errorf("menuService.Delete: %w", err)
	}

	return nil
}

func (s *menuService) AddItem(ctx context.Context, menuID string, item *domain.MenuItem) (*domain.MenuItem, error) {
	menu, err := s.menuRepo.FindByID(ctx, menuID)
	if err != nil {
		return nil, fmt.Errorf("menuService.AddItem: find menu: %w", err)
	}
	if menu == nil {
		return nil, fmt.Errorf("menu not found")
	}

	now := time.Now()
	item.ID = util.NewID()
	item.MenuID = menuID
	item.CreatedAt = now
	item.UpdatedAt = now

	if err := s.menuItemRepo.Create(ctx, item); err != nil {
		return nil, fmt.Errorf("menuService.AddItem: %w", err)
	}

	return item, nil
}

func (s *menuService) UpdateItem(ctx context.Context, id string, item *domain.MenuItem) (*domain.MenuItem, error) {
	existing, err := s.menuItemRepo.FindByMenuID(ctx, item.MenuID)
	if err != nil {
		return nil, fmt.Errorf("menuService.UpdateItem: %w", err)
	}

	// Find the specific item
	var found *domain.MenuItem
	for _, mi := range existing {
		if mi.ID == id {
			found = mi
			break
		}
	}
	if found == nil {
		return nil, fmt.Errorf("menu item not found")
	}

	item.ID = id
	item.UpdatedAt = time.Now()

	if err := s.menuItemRepo.Update(ctx, item); err != nil {
		return nil, fmt.Errorf("menuService.UpdateItem: %w", err)
	}

	return item, nil
}

func (s *menuService) DeleteItem(ctx context.Context, id string) error {
	if err := s.menuItemRepo.Delete(ctx, id); err != nil {
		return fmt.Errorf("menuService.DeleteItem: %w", err)
	}
	return nil
}
