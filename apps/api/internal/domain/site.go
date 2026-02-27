package domain

import (
	"encoding/json"
	"time"
)

// SectionType defines the type of a landing page section.
type SectionType string

const (
	SectionTypeHero         SectionType = "hero"
	SectionTypeFeatures     SectionType = "features"
	SectionTypeAbout        SectionType = "about"
	SectionTypeTestimonials SectionType = "testimonials"
	SectionTypePricing      SectionType = "pricing"
	SectionTypeFAQ          SectionType = "faq"
	SectionTypeCTA          SectionType = "cta"
	SectionTypeGallery      SectionType = "gallery"
	SectionTypeTeam         SectionType = "team"
	SectionTypeStats        SectionType = "stats"
	SectionTypeContact      SectionType = "contact"
	SectionTypeCustom       SectionType = "custom"
)

// Site represents a landing page site.
type Site struct {
	ID          string     `json:"id"`
	Slug        string     `json:"slug"`
	Name        string     `json:"name"`
	Description string     `json:"description"`
	IsActive    bool       `json:"is_active"`
	CreatedBy   string     `json:"created_by"`
	CreatedAt   time.Time  `json:"created_at"`
	UpdatedAt   time.Time  `json:"updated_at"`
	DeletedAt   *time.Time `json:"deleted_at,omitempty"`

	// Relations (populated on demand)
	Settings *SiteSettings `json:"settings,omitempty"`
	Sections []*Section    `json:"sections,omitempty"`
	Menus    []*Menu       `json:"menus,omitempty"`
}

// SiteSettings holds all SEO, OG, and meta configuration for a site.
type SiteSettings struct {
	ID      string `json:"id"`
	SiteID  string `json:"site_id"`

	// Basic SEO
	MetaTitle       string `json:"meta_title"`
	MetaDescription string `json:"meta_description"`
	MetaKeywords    string `json:"meta_keywords"`
	CanonicalURL    string `json:"canonical_url"`

	// Open Graph
	OGTitle       string `json:"og_title"`
	OGDescription string `json:"og_description"`
	OGImage       string `json:"og_image"`
	OGType        string `json:"og_type"`
	OGSiteName    string `json:"og_site_name"`
	OGLocale      string `json:"og_locale"`

	// Twitter Card
	TwitterCard        string `json:"twitter_card"`
	TwitterSite        string `json:"twitter_site"`
	TwitterCreator     string `json:"twitter_creator"`
	TwitterTitle       string `json:"twitter_title"`
	TwitterDescription string `json:"twitter_description"`
	TwitterImage       string `json:"twitter_image"`

	// Favicon & Icons
	FaviconURL    string `json:"favicon_url"`
	AppleTouchIcon string `json:"apple_touch_icon"`

	// Analytics
	GoogleAnalyticsID string `json:"google_analytics_id"`
	GoogleTagManagerID string `json:"google_tag_manager_id"`
	FacebookPixelID   string `json:"facebook_pixel_id"`

	// Branding
	LogoURL       string `json:"logo_url"`
	LogoDarkURL   string `json:"logo_dark_url"`
	PrimaryColor  string `json:"primary_color"`
	SecondaryColor string `json:"secondary_color"`
	FontFamily    string `json:"font_family"`

	// Custom
	CustomHeadHTML string          `json:"custom_head_html"`
	CustomBodyHTML string          `json:"custom_body_html"`
	ExtraMeta      json.RawMessage `json:"extra_meta"` // JSONB for extensibility

	CreatedAt time.Time `json:"created_at"`
	UpdatedAt time.Time `json:"updated_at"`
}

// Section represents a section of a landing page.
type Section struct {
	ID          string          `json:"id"`
	SiteID      string          `json:"site_id"`
	Type        SectionType     `json:"type"`
	Title       string          `json:"title"`
	Subtitle    string          `json:"subtitle"`
	Content     string          `json:"content"`
	ImageURL    string          `json:"image_url"`
	VideoURL    string          `json:"video_url"`
	BackgroundColor string      `json:"background_color"`
	BackgroundImage string      `json:"background_image"`
	TextColor   string          `json:"text_color"`
	IsVisible   bool            `json:"is_visible"`
	SortOrder   int             `json:"sort_order"`
	Settings    json.RawMessage `json:"settings"` // JSONB for type-specific settings
	CreatedAt   time.Time       `json:"created_at"`
	UpdatedAt   time.Time       `json:"updated_at"`
	DeletedAt   *time.Time      `json:"deleted_at,omitempty"`

	// Relations
	Items []*SectionItem `json:"items,omitempty"`
}

// SectionItem represents an item within a section (e.g., a feature card, testimonial).
type SectionItem struct {
	ID          string          `json:"id"`
	SectionID   string          `json:"section_id"`
	Title       string          `json:"title"`
	Subtitle    string          `json:"subtitle"`
	Description string          `json:"description"`
	ImageURL    string          `json:"image_url"`
	IconName    string          `json:"icon_name"`
	LinkURL     string          `json:"link_url"`
	LinkText    string          `json:"link_text"`
	BadgeText   string          `json:"badge_text"`
	AuthorName  string          `json:"author_name"`
	AuthorTitle string          `json:"author_title"`
	AuthorImage string          `json:"author_image"`
	Rating      int             `json:"rating"`
	Price       string          `json:"price"`
	PricePeriod string          `json:"price_period"`
	IsHighlighted bool          `json:"is_highlighted"`
	IsVisible   bool            `json:"is_visible"`
	SortOrder   int             `json:"sort_order"`
	ExtraData   json.RawMessage `json:"extra_data"` // JSONB for extensibility
	CreatedAt   time.Time       `json:"created_at"`
	UpdatedAt   time.Time       `json:"updated_at"`
	DeletedAt   *time.Time      `json:"deleted_at,omitempty"`
}

// Media represents an uploaded media file.
type Media struct {
	ID          string     `json:"id"`
	UploadedBy  string     `json:"uploaded_by"`
	FileName    string     `json:"file_name"`
	FileSize    int64      `json:"file_size"`
	MimeType    string     `json:"mime_type"`
	URL         string     `json:"url"`
	StoragePath string     `json:"storage_path"`
	AltText     string     `json:"alt_text"`
	Width       int        `json:"width"`
	Height      int        `json:"height"`
	CreatedAt   time.Time  `json:"created_at"`
	DeletedAt   *time.Time `json:"deleted_at,omitempty"`
}

// Menu represents a navigation menu.
type Menu struct {
	ID        string      `json:"id"`
	SiteID    string      `json:"site_id"`
	Name      string      `json:"name"`
	Location  string      `json:"location"` // header, footer, sidebar
	IsActive  bool        `json:"is_active"`
	CreatedAt time.Time   `json:"created_at"`
	UpdatedAt time.Time   `json:"updated_at"`

	// Relations
	Items []*MenuItem `json:"items,omitempty"`
}

// MenuItem represents a single link in a menu.
type MenuItem struct {
	ID         string     `json:"id"`
	MenuID     string     `json:"menu_id"`
	ParentID   *string    `json:"parent_id,omitempty"`
	Label      string     `json:"label"`
	URL        string     `json:"url"`
	Target     string     `json:"target"` // _self, _blank
	IconName   string     `json:"icon_name"`
	SortOrder  int        `json:"sort_order"`
	IsActive   bool       `json:"is_active"`
	CreatedAt  time.Time  `json:"created_at"`
	UpdatedAt  time.Time  `json:"updated_at"`

	// Relations
	Children []*MenuItem `json:"children,omitempty"`
}

// AuditLog records admin actions.
type AuditLog struct {
	ID         string          `json:"id"`
	UserID     string          `json:"user_id"`
	Action     string          `json:"action"`
	Resource   string          `json:"resource"`
	ResourceID string          `json:"resource_id"`
	OldData    json.RawMessage `json:"old_data,omitempty"`
	NewData    json.RawMessage `json:"new_data,omitempty"`
	IPAddress  string          `json:"ip_address"`
	UserAgent  string          `json:"user_agent"`
	CreatedAt  time.Time       `json:"created_at"`
}

// --- DTOs ---

type CreateSiteRequest struct {
	Slug        string `json:"slug" validate:"required,min=2,max=100,alphanum"`
	Name        string `json:"name" validate:"required,min=2,max=255"`
	Description string `json:"description" validate:"max=1000"`
}

type UpdateSiteRequest struct {
	Slug        *string `json:"slug" validate:"omitempty,min=2,max=100,alphanum"`
	Name        *string `json:"name" validate:"omitempty,min=2,max=255"`
	Description *string `json:"description" validate:"omitempty,max=1000"`
	IsActive    *bool   `json:"is_active"`
}

type UpdateSiteSettingsRequest struct {
	MetaTitle          *string          `json:"meta_title" validate:"omitempty,max=255"`
	MetaDescription    *string          `json:"meta_description" validate:"omitempty,max=500"`
	MetaKeywords       *string          `json:"meta_keywords" validate:"omitempty,max=500"`
	CanonicalURL       *string          `json:"canonical_url" validate:"omitempty,url"`
	OGTitle            *string          `json:"og_title" validate:"omitempty,max=255"`
	OGDescription      *string          `json:"og_description" validate:"omitempty,max=500"`
	OGImage            *string          `json:"og_image" validate:"omitempty,url"`
	OGType             *string          `json:"og_type" validate:"omitempty,max=50"`
	OGSiteName         *string          `json:"og_site_name" validate:"omitempty,max=255"`
	OGLocale           *string          `json:"og_locale" validate:"omitempty,max=20"`
	TwitterCard        *string          `json:"twitter_card" validate:"omitempty,oneof=summary summary_large_image app player"`
	TwitterSite        *string          `json:"twitter_site" validate:"omitempty,max=50"`
	TwitterCreator     *string          `json:"twitter_creator" validate:"omitempty,max=50"`
	TwitterTitle       *string          `json:"twitter_title" validate:"omitempty,max=255"`
	TwitterDescription *string          `json:"twitter_description" validate:"omitempty,max=500"`
	TwitterImage       *string          `json:"twitter_image" validate:"omitempty,url"`
	FaviconURL         *string          `json:"favicon_url" validate:"omitempty,url"`
	AppleTouchIcon     *string          `json:"apple_touch_icon" validate:"omitempty,url"`
	GoogleAnalyticsID  *string          `json:"google_analytics_id" validate:"omitempty,max=50"`
	GoogleTagManagerID *string          `json:"google_tag_manager_id" validate:"omitempty,max=50"`
	FacebookPixelID    *string          `json:"facebook_pixel_id" validate:"omitempty,max=50"`
	LogoURL            *string          `json:"logo_url" validate:"omitempty,url"`
	LogoDarkURL        *string          `json:"logo_dark_url" validate:"omitempty,url"`
	PrimaryColor       *string          `json:"primary_color" validate:"omitempty,max=20"`
	SecondaryColor     *string          `json:"secondary_color" validate:"omitempty,max=20"`
	FontFamily         *string          `json:"font_family" validate:"omitempty,max=100"`
	CustomHeadHTML     *string          `json:"custom_head_html"`
	CustomBodyHTML     *string          `json:"custom_body_html"`
	ExtraMeta          *json.RawMessage `json:"extra_meta"`
}

type CreateSectionRequest struct {
	Type            SectionType      `json:"type" validate:"required"`
	Title           string           `json:"title" validate:"max=255"`
	Subtitle        string           `json:"subtitle" validate:"max=500"`
	Content         string           `json:"content"`
	ImageURL        string           `json:"image_url" validate:"omitempty,url"`
	VideoURL        string           `json:"video_url" validate:"omitempty,url"`
	BackgroundColor string           `json:"background_color" validate:"omitempty,max=20"`
	BackgroundImage string           `json:"background_image" validate:"omitempty,url"`
	TextColor       string           `json:"text_color" validate:"omitempty,max=20"`
	IsVisible       bool             `json:"is_visible"`
	SortOrder       int              `json:"sort_order"`
	Settings        *json.RawMessage `json:"settings"`
}

type UpdateSectionRequest struct {
	Type            *SectionType     `json:"type"`
	Title           *string          `json:"title" validate:"omitempty,max=255"`
	Subtitle        *string          `json:"subtitle" validate:"omitempty,max=500"`
	Content         *string          `json:"content"`
	ImageURL        *string          `json:"image_url" validate:"omitempty,url"`
	VideoURL        *string          `json:"video_url" validate:"omitempty,url"`
	BackgroundColor *string          `json:"background_color" validate:"omitempty,max=20"`
	BackgroundImage *string          `json:"background_image" validate:"omitempty,url"`
	TextColor       *string          `json:"text_color" validate:"omitempty,max=20"`
	IsVisible       *bool            `json:"is_visible"`
	SortOrder       *int             `json:"sort_order"`
	Settings        *json.RawMessage `json:"settings"`
}

type ReorderSectionsRequest struct {
	SiteID string   `json:"site_id" validate:"required"`
	IDs    []string `json:"ids" validate:"required,min=1"`
}

type CreateSectionItemRequest struct {
	Title         string           `json:"title" validate:"max=255"`
	Subtitle      string           `json:"subtitle" validate:"max=500"`
	Description   string           `json:"description"`
	ImageURL      string           `json:"image_url" validate:"omitempty,url"`
	IconName      string           `json:"icon_name" validate:"max=100"`
	LinkURL       string           `json:"link_url" validate:"omitempty,url"`
	LinkText      string           `json:"link_text" validate:"max=100"`
	BadgeText     string           `json:"badge_text" validate:"max=50"`
	AuthorName    string           `json:"author_name" validate:"max=100"`
	AuthorTitle   string           `json:"author_title" validate:"max=100"`
	AuthorImage   string           `json:"author_image" validate:"omitempty,url"`
	Rating        int              `json:"rating" validate:"min=0,max=5"`
	Price         string           `json:"price" validate:"max=50"`
	PricePeriod   string           `json:"price_period" validate:"max=50"`
	IsHighlighted bool             `json:"is_highlighted"`
	IsVisible     bool             `json:"is_visible"`
	SortOrder     int              `json:"sort_order"`
	ExtraData     *json.RawMessage `json:"extra_data"`
}

type UpdateSectionItemRequest struct {
	Title         *string          `json:"title" validate:"omitempty,max=255"`
	Subtitle      *string          `json:"subtitle" validate:"omitempty,max=500"`
	Description   *string          `json:"description"`
	ImageURL      *string          `json:"image_url" validate:"omitempty,url"`
	IconName      *string          `json:"icon_name" validate:"omitempty,max=100"`
	LinkURL       *string          `json:"link_url" validate:"omitempty,url"`
	LinkText      *string          `json:"link_text" validate:"omitempty,max=100"`
	BadgeText     *string          `json:"badge_text" validate:"omitempty,max=50"`
	AuthorName    *string          `json:"author_name" validate:"omitempty,max=100"`
	AuthorTitle   *string          `json:"author_title" validate:"omitempty,max=100"`
	AuthorImage   *string          `json:"author_image" validate:"omitempty,url"`
	Rating        *int             `json:"rating" validate:"omitempty,min=0,max=5"`
	Price         *string          `json:"price" validate:"omitempty,max=50"`
	PricePeriod   *string          `json:"price_period" validate:"omitempty,max=50"`
	IsHighlighted *bool            `json:"is_highlighted"`
	IsVisible     *bool            `json:"is_visible"`
	SortOrder     *int             `json:"sort_order"`
	ExtraData     *json.RawMessage `json:"extra_data"`
}

// SiteFilter is used for filtering sites in list queries.
type SiteFilter struct {
	Page     int
	PerPage  int
	Search   string
	IsActive *bool
}

// SectionFilter is used for filtering sections.
type SectionFilter struct {
	SiteID    string
	Type      *SectionType
	IsVisible *bool
}

// AuditLogFilter is used for filtering audit logs.
type AuditLogFilter struct {
	Page       int
	PerPage    int
	UserID     string
	Resource   string
	ResourceID string
	Action     string
}
