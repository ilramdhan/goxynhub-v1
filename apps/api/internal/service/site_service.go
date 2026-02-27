package service

import (
	"context"
	"fmt"
	"time"

	"github.com/yourusername/landing-cms/api/internal/domain"
	"github.com/yourusername/landing-cms/api/internal/util"
	"go.uber.org/zap"
)

type siteService struct {
	siteRepo         domain.SiteRepository
	settingsRepo     domain.SiteSettingsRepository
	sectionRepo      domain.SectionRepository
	sectionItemRepo  domain.SectionItemRepository
	menuRepo         domain.MenuRepository
	logger           *zap.Logger
}

// NewSiteService creates a new site service.
func NewSiteService(
	siteRepo domain.SiteRepository,
	settingsRepo domain.SiteSettingsRepository,
	sectionRepo domain.SectionRepository,
	sectionItemRepo domain.SectionItemRepository,
	menuRepo domain.MenuRepository,
	logger *zap.Logger,
) domain.SiteService {
	return &siteService{
		siteRepo:        siteRepo,
		settingsRepo:    settingsRepo,
		sectionRepo:     sectionRepo,
		sectionItemRepo: sectionItemRepo,
		menuRepo:        menuRepo,
		logger:          logger,
	}
}

func (s *siteService) GetByID(ctx context.Context, id string) (*domain.Site, error) {
	site, err := s.siteRepo.FindByID(ctx, id)
	if err != nil {
		return nil, fmt.Errorf("siteService.GetByID: %w", err)
	}
	return site, nil
}

func (s *siteService) GetBySlug(ctx context.Context, slug string) (*domain.Site, error) {
	site, err := s.siteRepo.FindBySlug(ctx, slug)
	if err != nil {
		return nil, fmt.Errorf("siteService.GetBySlug: %w", err)
	}
	return site, nil
}

// GetFullSite returns a site with all its settings, sections (with items), and menus.
func (s *siteService) GetFullSite(ctx context.Context, slug string) (*domain.Site, error) {
	site, err := s.siteRepo.FindBySlug(ctx, slug)
	if err != nil {
		return nil, fmt.Errorf("siteService.GetFullSite: find site: %w", err)
	}
	if site == nil {
		return nil, nil
	}

	// Load settings
	settings, err := s.settingsRepo.FindBySiteID(ctx, site.ID)
	if err != nil {
		return nil, fmt.Errorf("siteService.GetFullSite: load settings: %w", err)
	}
	site.Settings = settings

	// Load sections (visible only for public)
	isVisible := true
	sections, err := s.sectionRepo.FindBySiteID(ctx, domain.SectionFilter{
		SiteID:    site.ID,
		IsVisible: &isVisible,
	})
	if err != nil {
		return nil, fmt.Errorf("siteService.GetFullSite: load sections: %w", err)
	}

	// Load items for each section
	for _, section := range sections {
		items, err := s.sectionItemRepo.FindBySectionID(ctx, section.ID)
		if err != nil {
			return nil, fmt.Errorf("siteService.GetFullSite: load section items: %w", err)
		}
		section.Items = items
	}
	site.Sections = sections

	// Load menus
	menus, err := s.menuRepo.FindBySiteID(ctx, site.ID)
	if err != nil {
		return nil, fmt.Errorf("siteService.GetFullSite: load menus: %w", err)
	}
	site.Menus = menus

	return site, nil
}

func (s *siteService) List(ctx context.Context, filter domain.SiteFilter) ([]*domain.Site, int, error) {
	sites, total, err := s.siteRepo.FindAll(ctx, filter)
	if err != nil {
		return nil, 0, fmt.Errorf("siteService.List: %w", err)
	}
	return sites, total, nil
}

func (s *siteService) Create(ctx context.Context, req *domain.CreateSiteRequest, userID string) (*domain.Site, error) {
	// Check slug uniqueness
	existing, err := s.siteRepo.FindBySlug(ctx, req.Slug)
	if err != nil {
		return nil, fmt.Errorf("siteService.Create: check slug: %w", err)
	}
	if existing != nil {
		return nil, fmt.Errorf("slug '%s' is already taken", req.Slug)
	}

	now := time.Now()
	site := &domain.Site{
		ID:          util.NewID(),
		Slug:        req.Slug,
		Name:        req.Name,
		Description: req.Description,
		IsActive:    true,
		CreatedBy:   userID,
		CreatedAt:   now,
		UpdatedAt:   now,
	}

	if err := s.siteRepo.Create(ctx, site); err != nil {
		return nil, fmt.Errorf("siteService.Create: %w", err)
	}

	// Create default settings
	defaultSettings := &domain.SiteSettings{
		ID:        util.NewID(),
		SiteID:    site.ID,
		OGType:    "website",
		CreatedAt: now,
		UpdatedAt: now,
	}
	if err := s.settingsRepo.Upsert(ctx, defaultSettings); err != nil {
		s.logger.Warn("failed to create default settings", zap.String("site_id", site.ID), zap.Error(err))
	}

	s.logger.Info("site created", zap.String("site_id", site.ID), zap.String("slug", site.Slug))
	return site, nil
}

func (s *siteService) Update(ctx context.Context, id string, req *domain.UpdateSiteRequest) (*domain.Site, error) {
	site, err := s.siteRepo.FindByID(ctx, id)
	if err != nil {
		return nil, fmt.Errorf("siteService.Update: find site: %w", err)
	}
	if site == nil {
		return nil, fmt.Errorf("site not found")
	}

	// Check slug uniqueness if changing
	if req.Slug != nil && *req.Slug != site.Slug {
		existing, err := s.siteRepo.FindBySlug(ctx, *req.Slug)
		if err != nil {
			return nil, fmt.Errorf("siteService.Update: check slug: %w", err)
		}
		if existing != nil {
			return nil, fmt.Errorf("slug '%s' is already taken", *req.Slug)
		}
		site.Slug = *req.Slug
	}

	if req.Name != nil {
		site.Name = *req.Name
	}
	if req.Description != nil {
		site.Description = *req.Description
	}
	if req.IsActive != nil {
		site.IsActive = *req.IsActive
	}

	site.UpdatedAt = time.Now()

	if err := s.siteRepo.Update(ctx, site); err != nil {
		return nil, fmt.Errorf("siteService.Update: %w", err)
	}

	return site, nil
}

func (s *siteService) Delete(ctx context.Context, id string) error {
	site, err := s.siteRepo.FindByID(ctx, id)
	if err != nil {
		return fmt.Errorf("siteService.Delete: find site: %w", err)
	}
	if site == nil {
		return fmt.Errorf("site not found")
	}

	if err := s.siteRepo.Delete(ctx, id); err != nil {
		return fmt.Errorf("siteService.Delete: %w", err)
	}

	s.logger.Info("site deleted", zap.String("site_id", id))
	return nil
}

// --- Site Settings Service ---

type siteSettingsService struct {
	settingsRepo domain.SiteSettingsRepository
	siteRepo     domain.SiteRepository
	logger       *zap.Logger
}

// NewSiteSettingsService creates a new site settings service.
func NewSiteSettingsService(
	settingsRepo domain.SiteSettingsRepository,
	siteRepo domain.SiteRepository,
	logger *zap.Logger,
) domain.SiteSettingsService {
	return &siteSettingsService{
		settingsRepo: settingsRepo,
		siteRepo:     siteRepo,
		logger:       logger,
	}
}

func (s *siteSettingsService) GetBySiteID(ctx context.Context, siteID string) (*domain.SiteSettings, error) {
	settings, err := s.settingsRepo.FindBySiteID(ctx, siteID)
	if err != nil {
		return nil, fmt.Errorf("siteSettingsService.GetBySiteID: %w", err)
	}
	return settings, nil
}

func (s *siteSettingsService) Update(ctx context.Context, siteID string, req *domain.UpdateSiteSettingsRequest) (*domain.SiteSettings, error) {
	// Verify site exists
	site, err := s.siteRepo.FindByID(ctx, siteID)
	if err != nil {
		return nil, fmt.Errorf("siteSettingsService.Update: find site: %w", err)
	}
	if site == nil {
		return nil, fmt.Errorf("site not found")
	}

	// Get existing or create new
	settings, err := s.settingsRepo.FindBySiteID(ctx, siteID)
	if err != nil {
		return nil, fmt.Errorf("siteSettingsService.Update: find settings: %w", err)
	}

	now := time.Now()
	if settings == nil {
		settings = &domain.SiteSettings{
			ID:        util.NewID(),
			SiteID:    siteID,
			CreatedAt: now,
		}
	}

	// Apply updates
	if req.MetaTitle != nil {
		settings.MetaTitle = *req.MetaTitle
	}
	if req.MetaDescription != nil {
		settings.MetaDescription = *req.MetaDescription
	}
	if req.MetaKeywords != nil {
		settings.MetaKeywords = *req.MetaKeywords
	}
	if req.CanonicalURL != nil {
		settings.CanonicalURL = *req.CanonicalURL
	}
	if req.OGTitle != nil {
		settings.OGTitle = *req.OGTitle
	}
	if req.OGDescription != nil {
		settings.OGDescription = *req.OGDescription
	}
	if req.OGImage != nil {
		settings.OGImage = *req.OGImage
	}
	if req.OGType != nil {
		settings.OGType = *req.OGType
	}
	if req.OGSiteName != nil {
		settings.OGSiteName = *req.OGSiteName
	}
	if req.OGLocale != nil {
		settings.OGLocale = *req.OGLocale
	}
	if req.TwitterCard != nil {
		settings.TwitterCard = *req.TwitterCard
	}
	if req.TwitterSite != nil {
		settings.TwitterSite = *req.TwitterSite
	}
	if req.TwitterCreator != nil {
		settings.TwitterCreator = *req.TwitterCreator
	}
	if req.TwitterTitle != nil {
		settings.TwitterTitle = *req.TwitterTitle
	}
	if req.TwitterDescription != nil {
		settings.TwitterDescription = *req.TwitterDescription
	}
	if req.TwitterImage != nil {
		settings.TwitterImage = *req.TwitterImage
	}
	if req.FaviconURL != nil {
		settings.FaviconURL = *req.FaviconURL
	}
	if req.AppleTouchIcon != nil {
		settings.AppleTouchIcon = *req.AppleTouchIcon
	}
	if req.GoogleAnalyticsID != nil {
		settings.GoogleAnalyticsID = *req.GoogleAnalyticsID
	}
	if req.GoogleTagManagerID != nil {
		settings.GoogleTagManagerID = *req.GoogleTagManagerID
	}
	if req.FacebookPixelID != nil {
		settings.FacebookPixelID = *req.FacebookPixelID
	}
	if req.LogoURL != nil {
		settings.LogoURL = *req.LogoURL
	}
	if req.LogoDarkURL != nil {
		settings.LogoDarkURL = *req.LogoDarkURL
	}
	if req.PrimaryColor != nil {
		settings.PrimaryColor = *req.PrimaryColor
	}
	if req.SecondaryColor != nil {
		settings.SecondaryColor = *req.SecondaryColor
	}
	if req.FontFamily != nil {
		settings.FontFamily = *req.FontFamily
	}
	if req.CustomHeadHTML != nil {
		settings.CustomHeadHTML = *req.CustomHeadHTML
	}
	if req.CustomBodyHTML != nil {
		settings.CustomBodyHTML = *req.CustomBodyHTML
	}
	if req.ExtraMeta != nil {
		settings.ExtraMeta = *req.ExtraMeta
	}

	settings.UpdatedAt = now

	if err := s.settingsRepo.Upsert(ctx, settings); err != nil {
		return nil, fmt.Errorf("siteSettingsService.Update: upsert: %w", err)
	}

	return settings, nil
}
