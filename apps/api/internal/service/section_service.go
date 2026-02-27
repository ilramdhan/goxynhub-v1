package service

import (
	"context"
	"fmt"
	"time"

	"github.com/yourusername/landing-cms/api/internal/domain"
	"github.com/yourusername/landing-cms/api/internal/util"
	"go.uber.org/zap"
)

type sectionService struct {
	sectionRepo domain.SectionRepository
	siteRepo    domain.SiteRepository
	logger      *zap.Logger
}

// NewSectionService creates a new section service.
func NewSectionService(
	sectionRepo domain.SectionRepository,
	siteRepo domain.SiteRepository,
	logger *zap.Logger,
) domain.SectionService {
	return &sectionService{
		sectionRepo: sectionRepo,
		siteRepo:    siteRepo,
		logger:      logger,
	}
}

func (s *sectionService) GetByID(ctx context.Context, id string) (*domain.Section, error) {
	section, err := s.sectionRepo.FindByID(ctx, id)
	if err != nil {
		return nil, fmt.Errorf("sectionService.GetByID: %w", err)
	}
	return section, nil
}

func (s *sectionService) ListBySite(ctx context.Context, filter domain.SectionFilter) ([]*domain.Section, error) {
	sections, err := s.sectionRepo.FindBySiteID(ctx, filter)
	if err != nil {
		return nil, fmt.Errorf("sectionService.ListBySite: %w", err)
	}
	return sections, nil
}

func (s *sectionService) Create(ctx context.Context, siteID string, req *domain.CreateSectionRequest) (*domain.Section, error) {
	// Verify site exists
	site, err := s.siteRepo.FindByID(ctx, siteID)
	if err != nil {
		return nil, fmt.Errorf("sectionService.Create: find site: %w", err)
	}
	if site == nil {
		return nil, fmt.Errorf("site not found")
	}

	now := time.Now()
	section := &domain.Section{
		ID:              util.NewID(),
		SiteID:          siteID,
		Type:            req.Type,
		Title:           req.Title,
		Subtitle:        req.Subtitle,
		Content:         req.Content,
		ImageURL:        req.ImageURL,
		VideoURL:        req.VideoURL,
		BackgroundColor: req.BackgroundColor,
		BackgroundImage: req.BackgroundImage,
		TextColor:       req.TextColor,
		IsVisible:       req.IsVisible,
		SortOrder:       req.SortOrder,
		CreatedAt:       now,
		UpdatedAt:       now,
	}

	if req.Settings != nil {
		section.Settings = *req.Settings
	}

	if err := s.sectionRepo.Create(ctx, section); err != nil {
		return nil, fmt.Errorf("sectionService.Create: %w", err)
	}

	s.logger.Info("section created",
		zap.String("section_id", section.ID),
		zap.String("site_id", siteID),
		zap.String("type", string(section.Type)),
	)

	return section, nil
}

func (s *sectionService) Update(ctx context.Context, id string, req *domain.UpdateSectionRequest) (*domain.Section, error) {
	section, err := s.sectionRepo.FindByID(ctx, id)
	if err != nil {
		return nil, fmt.Errorf("sectionService.Update: find section: %w", err)
	}
	if section == nil {
		return nil, fmt.Errorf("section not found")
	}

	if req.Type != nil {
		section.Type = *req.Type
	}
	if req.Title != nil {
		section.Title = *req.Title
	}
	if req.Subtitle != nil {
		section.Subtitle = *req.Subtitle
	}
	if req.Content != nil {
		section.Content = *req.Content
	}
	if req.ImageURL != nil {
		section.ImageURL = *req.ImageURL
	}
	if req.VideoURL != nil {
		section.VideoURL = *req.VideoURL
	}
	if req.BackgroundColor != nil {
		section.BackgroundColor = *req.BackgroundColor
	}
	if req.BackgroundImage != nil {
		section.BackgroundImage = *req.BackgroundImage
	}
	if req.TextColor != nil {
		section.TextColor = *req.TextColor
	}
	if req.IsVisible != nil {
		section.IsVisible = *req.IsVisible
	}
	if req.SortOrder != nil {
		section.SortOrder = *req.SortOrder
	}
	if req.Settings != nil {
		section.Settings = *req.Settings
	}

	section.UpdatedAt = time.Now()

	if err := s.sectionRepo.Update(ctx, section); err != nil {
		return nil, fmt.Errorf("sectionService.Update: %w", err)
	}

	return section, nil
}

func (s *sectionService) Delete(ctx context.Context, id string) error {
	section, err := s.sectionRepo.FindByID(ctx, id)
	if err != nil {
		return fmt.Errorf("sectionService.Delete: find section: %w", err)
	}
	if section == nil {
		return fmt.Errorf("section not found")
	}

	if err := s.sectionRepo.Delete(ctx, id); err != nil {
		return fmt.Errorf("sectionService.Delete: %w", err)
	}

	return nil
}

func (s *sectionService) Reorder(ctx context.Context, req *domain.ReorderSectionsRequest) error {
	if err := s.sectionRepo.Reorder(ctx, req.SiteID, req.IDs); err != nil {
		return fmt.Errorf("sectionService.Reorder: %w", err)
	}
	return nil
}

// --- Section Item Service ---

type sectionItemService struct {
	itemRepo    domain.SectionItemRepository
	sectionRepo domain.SectionRepository
	logger      *zap.Logger
}

// NewSectionItemService creates a new section item service.
func NewSectionItemService(
	itemRepo domain.SectionItemRepository,
	sectionRepo domain.SectionRepository,
	logger *zap.Logger,
) domain.SectionItemService {
	return &sectionItemService{
		itemRepo:    itemRepo,
		sectionRepo: sectionRepo,
		logger:      logger,
	}
}

func (s *sectionItemService) GetByID(ctx context.Context, id string) (*domain.SectionItem, error) {
	item, err := s.itemRepo.FindByID(ctx, id)
	if err != nil {
		return nil, fmt.Errorf("sectionItemService.GetByID: %w", err)
	}
	return item, nil
}

func (s *sectionItemService) ListBySection(ctx context.Context, sectionID string) ([]*domain.SectionItem, error) {
	items, err := s.itemRepo.FindBySectionID(ctx, sectionID)
	if err != nil {
		return nil, fmt.Errorf("sectionItemService.ListBySection: %w", err)
	}
	return items, nil
}

func (s *sectionItemService) Create(ctx context.Context, sectionID string, req *domain.CreateSectionItemRequest) (*domain.SectionItem, error) {
	// Verify section exists
	section, err := s.sectionRepo.FindByID(ctx, sectionID)
	if err != nil {
		return nil, fmt.Errorf("sectionItemService.Create: find section: %w", err)
	}
	if section == nil {
		return nil, fmt.Errorf("section not found")
	}

	now := time.Now()
	item := &domain.SectionItem{
		ID:            util.NewID(),
		SectionID:     sectionID,
		Title:         req.Title,
		Subtitle:      req.Subtitle,
		Description:   req.Description,
		ImageURL:      req.ImageURL,
		IconName:      req.IconName,
		LinkURL:       req.LinkURL,
		LinkText:      req.LinkText,
		BadgeText:     req.BadgeText,
		AuthorName:    req.AuthorName,
		AuthorTitle:   req.AuthorTitle,
		AuthorImage:   req.AuthorImage,
		Rating:        req.Rating,
		Price:         req.Price,
		PricePeriod:   req.PricePeriod,
		IsHighlighted: req.IsHighlighted,
		IsVisible:     req.IsVisible,
		SortOrder:     req.SortOrder,
		CreatedAt:     now,
		UpdatedAt:     now,
	}

	if req.ExtraData != nil {
		item.ExtraData = *req.ExtraData
	}

	if err := s.itemRepo.Create(ctx, item); err != nil {
		return nil, fmt.Errorf("sectionItemService.Create: %w", err)
	}

	return item, nil
}

func (s *sectionItemService) Update(ctx context.Context, id string, req *domain.UpdateSectionItemRequest) (*domain.SectionItem, error) {
	item, err := s.itemRepo.FindByID(ctx, id)
	if err != nil {
		return nil, fmt.Errorf("sectionItemService.Update: find item: %w", err)
	}
	if item == nil {
		return nil, fmt.Errorf("section item not found")
	}

	if req.Title != nil {
		item.Title = *req.Title
	}
	if req.Subtitle != nil {
		item.Subtitle = *req.Subtitle
	}
	if req.Description != nil {
		item.Description = *req.Description
	}
	if req.ImageURL != nil {
		item.ImageURL = *req.ImageURL
	}
	if req.IconName != nil {
		item.IconName = *req.IconName
	}
	if req.LinkURL != nil {
		item.LinkURL = *req.LinkURL
	}
	if req.LinkText != nil {
		item.LinkText = *req.LinkText
	}
	if req.BadgeText != nil {
		item.BadgeText = *req.BadgeText
	}
	if req.AuthorName != nil {
		item.AuthorName = *req.AuthorName
	}
	if req.AuthorTitle != nil {
		item.AuthorTitle = *req.AuthorTitle
	}
	if req.AuthorImage != nil {
		item.AuthorImage = *req.AuthorImage
	}
	if req.Rating != nil {
		item.Rating = *req.Rating
	}
	if req.Price != nil {
		item.Price = *req.Price
	}
	if req.PricePeriod != nil {
		item.PricePeriod = *req.PricePeriod
	}
	if req.IsHighlighted != nil {
		item.IsHighlighted = *req.IsHighlighted
	}
	if req.IsVisible != nil {
		item.IsVisible = *req.IsVisible
	}
	if req.SortOrder != nil {
		item.SortOrder = *req.SortOrder
	}
	if req.ExtraData != nil {
		item.ExtraData = *req.ExtraData
	}

	item.UpdatedAt = time.Now()

	if err := s.itemRepo.Update(ctx, item); err != nil {
		return nil, fmt.Errorf("sectionItemService.Update: %w", err)
	}

	return item, nil
}

func (s *sectionItemService) Delete(ctx context.Context, id string) error {
	item, err := s.itemRepo.FindByID(ctx, id)
	if err != nil {
		return fmt.Errorf("sectionItemService.Delete: find item: %w", err)
	}
	if item == nil {
		return fmt.Errorf("section item not found")
	}

	if err := s.itemRepo.Delete(ctx, id); err != nil {
		return fmt.Errorf("sectionItemService.Delete: %w", err)
	}

	return nil
}
