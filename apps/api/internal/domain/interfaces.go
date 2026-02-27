package domain

import "context"

// UserRepository defines the data access interface for users.
type UserRepository interface {
	FindByID(ctx context.Context, id string) (*User, error)
	FindByEmail(ctx context.Context, email string) (*User, error)
	FindAll(ctx context.Context, filter UserFilter) ([]*User, int, error)
	Create(ctx context.Context, user *User) error
	Update(ctx context.Context, user *User) error
	Delete(ctx context.Context, id string) error
}

// RefreshTokenRepository defines the data access interface for refresh tokens.
type RefreshTokenRepository interface {
	Create(ctx context.Context, token *RefreshToken) error
	FindByHash(ctx context.Context, tokenHash string) (*RefreshToken, error)
	RevokeByID(ctx context.Context, id string) error
	RevokeAllByUserID(ctx context.Context, userID string) error
	DeleteExpired(ctx context.Context) error
}

// SiteRepository defines the data access interface for sites.
type SiteRepository interface {
	FindByID(ctx context.Context, id string) (*Site, error)
	FindBySlug(ctx context.Context, slug string) (*Site, error)
	FindAll(ctx context.Context, filter SiteFilter) ([]*Site, int, error)
	Create(ctx context.Context, site *Site) error
	Update(ctx context.Context, site *Site) error
	Delete(ctx context.Context, id string) error
}

// SiteSettingsRepository defines the data access interface for site settings.
type SiteSettingsRepository interface {
	FindBySiteID(ctx context.Context, siteID string) (*SiteSettings, error)
	Upsert(ctx context.Context, settings *SiteSettings) error
}

// SectionRepository defines the data access interface for sections.
type SectionRepository interface {
	FindByID(ctx context.Context, id string) (*Section, error)
	FindBySiteID(ctx context.Context, filter SectionFilter) ([]*Section, error)
	Create(ctx context.Context, section *Section) error
	Update(ctx context.Context, section *Section) error
	Delete(ctx context.Context, id string) error
	Reorder(ctx context.Context, siteID string, ids []string) error
}

// SectionItemRepository defines the data access interface for section items.
type SectionItemRepository interface {
	FindByID(ctx context.Context, id string) (*SectionItem, error)
	FindBySectionID(ctx context.Context, sectionID string) ([]*SectionItem, error)
	Create(ctx context.Context, item *SectionItem) error
	Update(ctx context.Context, item *SectionItem) error
	Delete(ctx context.Context, id string) error
	Reorder(ctx context.Context, sectionID string, ids []string) error
}

// MediaRepository defines the data access interface for media files.
type MediaRepository interface {
	FindByID(ctx context.Context, id string) (*Media, error)
	FindAll(ctx context.Context, page, perPage int) ([]*Media, int, error)
	Create(ctx context.Context, media *Media) error
	Delete(ctx context.Context, id string) error
}

// MenuRepository defines the data access interface for menus.
type MenuRepository interface {
	FindByID(ctx context.Context, id string) (*Menu, error)
	FindBySiteID(ctx context.Context, siteID string) ([]*Menu, error)
	Create(ctx context.Context, menu *Menu) error
	Update(ctx context.Context, menu *Menu) error
	Delete(ctx context.Context, id string) error
}

// MenuItemRepository defines the data access interface for menu items.
type MenuItemRepository interface {
	FindByMenuID(ctx context.Context, menuID string) ([]*MenuItem, error)
	Create(ctx context.Context, item *MenuItem) error
	Update(ctx context.Context, item *MenuItem) error
	Delete(ctx context.Context, id string) error
}

// AuditLogRepository defines the data access interface for audit logs.
type AuditLogRepository interface {
	Create(ctx context.Context, log *AuditLog) error
	FindAll(ctx context.Context, filter AuditLogFilter) ([]*AuditLog, int, error)
}

// --- Service Interfaces ---

// AuthService defines the business logic interface for authentication.
type AuthService interface {
	Login(ctx context.Context, req *LoginRequest, userAgent, ipAddress string) (*LoginResponse, string, error)
	RefreshToken(ctx context.Context, refreshToken string, userAgent, ipAddress string) (*LoginResponse, string, error)
	Logout(ctx context.Context, refreshToken string) error
	GetCurrentUser(ctx context.Context, userID string) (*User, error)
}

// UserService defines the business logic interface for user management.
type UserService interface {
	GetByID(ctx context.Context, id string) (*User, error)
	List(ctx context.Context, filter UserFilter) ([]*User, int, error)
	Create(ctx context.Context, req *CreateUserRequest) (*User, error)
	Update(ctx context.Context, id string, req *UpdateUserRequest) (*User, error)
	ChangePassword(ctx context.Context, id string, req *ChangePasswordRequest) error
	Delete(ctx context.Context, id string) error
}

// SiteService defines the business logic interface for site management.
type SiteService interface {
	GetByID(ctx context.Context, id string) (*Site, error)
	GetBySlug(ctx context.Context, slug string) (*Site, error)
	GetFullSite(ctx context.Context, slug string) (*Site, error)
	List(ctx context.Context, filter SiteFilter) ([]*Site, int, error)
	Create(ctx context.Context, req *CreateSiteRequest, userID string) (*Site, error)
	Update(ctx context.Context, id string, req *UpdateSiteRequest) (*Site, error)
	Delete(ctx context.Context, id string) error
}

// SiteSettingsService defines the business logic interface for site settings.
type SiteSettingsService interface {
	GetBySiteID(ctx context.Context, siteID string) (*SiteSettings, error)
	Update(ctx context.Context, siteID string, req *UpdateSiteSettingsRequest) (*SiteSettings, error)
}

// SectionService defines the business logic interface for section management.
type SectionService interface {
	GetByID(ctx context.Context, id string) (*Section, error)
	ListBySite(ctx context.Context, filter SectionFilter) ([]*Section, error)
	Create(ctx context.Context, siteID string, req *CreateSectionRequest) (*Section, error)
	Update(ctx context.Context, id string, req *UpdateSectionRequest) (*Section, error)
	Delete(ctx context.Context, id string) error
	Reorder(ctx context.Context, req *ReorderSectionsRequest) error
}

// SectionItemService defines the business logic interface for section item management.
type SectionItemService interface {
	GetByID(ctx context.Context, id string) (*SectionItem, error)
	ListBySection(ctx context.Context, sectionID string) ([]*SectionItem, error)
	Create(ctx context.Context, sectionID string, req *CreateSectionItemRequest) (*SectionItem, error)
	Update(ctx context.Context, id string, req *UpdateSectionItemRequest) (*SectionItem, error)
	Delete(ctx context.Context, id string) error
}

// MediaService defines the business logic interface for media management.
type MediaService interface {
	GetByID(ctx context.Context, id string) (*Media, error)
	List(ctx context.Context, page, perPage int) ([]*Media, int, error)
	Upload(ctx context.Context, userID string, fileName string, fileData []byte, mimeType string) (*Media, error)
	Delete(ctx context.Context, id string) error
}

// MenuService defines the business logic interface for menu management.
type MenuService interface {
	GetBySiteID(ctx context.Context, siteID string) ([]*Menu, error)
	Create(ctx context.Context, siteID string, name, location string) (*Menu, error)
	Update(ctx context.Context, id string, name, location string, isActive bool) (*Menu, error)
	Delete(ctx context.Context, id string) error
	AddItem(ctx context.Context, menuID string, item *MenuItem) (*MenuItem, error)
	UpdateItem(ctx context.Context, id string, item *MenuItem) (*MenuItem, error)
	DeleteItem(ctx context.Context, id string) error
}

// AuditLogService defines the business logic interface for audit logging.
type AuditLogService interface {
	Log(ctx context.Context, log *AuditLog) error
	List(ctx context.Context, filter AuditLogFilter) ([]*AuditLog, int, error)
}
