package handler

import (
	"net/http"

	"github.com/gin-contrib/cors"
	"github.com/gin-gonic/gin"
	"github.com/yourusername/landing-cms/api/internal/config"
	"github.com/yourusername/landing-cms/api/internal/domain"
	"github.com/yourusername/landing-cms/api/internal/middleware"
	"github.com/yourusername/landing-cms/api/internal/util"
	"go.uber.org/zap"
)

// RouterDeps holds all handler dependencies for wiring.
type RouterDeps struct {
	Config              *config.Config
	Logger              *zap.Logger
	JWTManager          *util.JWTManager
	AuthService         domain.AuthService
	UserService         domain.UserService
	SiteService         domain.SiteService
	SiteSettingsService domain.SiteSettingsService
	SectionService      domain.SectionService
	SectionItemService  domain.SectionItemService
	MediaService        domain.MediaService
	MenuService         domain.MenuService
	AuditLogService     domain.AuditLogService
}

// NewRouter creates and configures the Gin router.
func NewRouter(deps RouterDeps) *gin.Engine {
	if deps.Config.IsProduction() {
		gin.SetMode(gin.ReleaseMode)
	}

	r := gin.New()

	// Global middleware
	r.Use(gin.Recovery())
	r.Use(middleware.Logger(deps.Logger))
	r.Use(middleware.SecurityHeaders())
	r.Use(middleware.RequestSizeLimit(10 << 20)) // 10MB

	// CORS
	corsConfig := cors.Config{
		AllowOrigins:     deps.Config.CORS.AllowedOrigins,
		AllowMethods:     []string{"GET", "POST", "PUT", "PATCH", "DELETE", "OPTIONS"},
		AllowHeaders:     []string{"Origin", "Content-Type", "Authorization", "X-Request-ID"},
		ExposeHeaders:    []string{"Content-Length"},
		AllowCredentials: true,
		MaxAge:           12 * 3600,
	}
	r.Use(cors.New(corsConfig))

	// Initialize handlers
	authHandler := NewAuthHandler(deps.AuthService, deps.Config, deps.Logger)
	siteHandler := NewSiteHandler(deps.SiteService, deps.SiteSettingsService, deps.Logger)
	sectionHandler := NewSectionHandler(deps.SectionService, deps.SectionItemService, deps.Logger)

	var userHandler *UserHandler
	if deps.UserService != nil {
		userHandler = NewUserHandler(deps.UserService, deps.Logger)
	}

	var mediaHandler *MediaHandler
	if deps.MediaService != nil {
		mediaHandler = NewMediaHandler(deps.MediaService, deps.Logger)
	}

	var menuHandler *MenuHandler
	if deps.MenuService != nil {
		menuHandler = NewMenuHandler(deps.MenuService, deps.Logger)
	}

	var auditLogHandler *AuditLogHandler
	if deps.AuditLogService != nil {
		auditLogHandler = NewAuditLogHandler(deps.AuditLogService, deps.Logger)
	}

	// Health check
	r.GET("/api/v1/health", func(c *gin.Context) {
		c.JSON(http.StatusOK, gin.H{"status": "ok", "version": "1.0.0"})
	})

	// Public routes
	public := r.Group("/api/v1")
	{
		// Auth
		public.POST("/auth/login", authHandler.Login)
		public.POST("/auth/refresh", authHandler.Refresh)
		public.POST("/auth/logout", authHandler.Logout)

		// Public site content
		public.GET("/sites/:slug", siteHandler.GetPublicSite)
		public.GET("/sites/:slug/settings", siteHandler.GetPublicSiteSettings)
	}

	// Protected routes (require JWT)
	authMiddleware := middleware.AuthMiddleware(deps.JWTManager)

	protected := r.Group("/api/v1")
	protected.Use(authMiddleware)
	{
		// Auth
		protected.GET("/auth/me", authHandler.Me)

		// Admin group
		admin := protected.Group("/admin")
		{
			// --- Sites ---
			admin.GET("/sites", siteHandler.ListSites)
			admin.GET("/sites/:id", siteHandler.GetSite)
			admin.POST("/sites", siteHandler.CreateSite)
			admin.PUT("/sites/:id", siteHandler.UpdateSite)
			admin.DELETE("/sites/:id",
				middleware.RequireRole(domain.RoleSuperAdmin, domain.RoleAdmin),
				siteHandler.DeleteSite,
			)

			// Site Settings
			admin.GET("/sites/:id/settings", siteHandler.GetSiteSettings)
			admin.PUT("/sites/:id/settings", siteHandler.UpdateSiteSettings)

			// --- Sections ---
			admin.GET("/sites/:id/sections", sectionHandler.ListSections)
			admin.POST("/sites/:id/sections", sectionHandler.CreateSection)
			admin.GET("/sections/:id", sectionHandler.GetSection)
			admin.PUT("/sections/:id", sectionHandler.UpdateSection)
			admin.DELETE("/sections/:id", sectionHandler.DeleteSection)
			admin.PUT("/sections/reorder", sectionHandler.ReorderSections)

			// Section Items
			admin.GET("/sections/:id/items", sectionHandler.ListSectionItems)
			admin.POST("/sections/:id/items", sectionHandler.CreateSectionItem)
			admin.PUT("/items/:id", sectionHandler.UpdateSectionItem)
			admin.DELETE("/items/:id", sectionHandler.DeleteSectionItem)

			// --- Users (super_admin and admin only) ---
			if userHandler != nil {
				userRoutes := admin.Group("/users")
				userRoutes.Use(middleware.RequireRole(domain.RoleSuperAdmin, domain.RoleAdmin))
				{
					userRoutes.GET("", userHandler.ListUsers)
					userRoutes.GET("/:id", userHandler.GetUser)
					userRoutes.POST("", userHandler.CreateUser)
					userRoutes.PUT("/:id", userHandler.UpdateUser)
					userRoutes.DELETE("/:id", middleware.RequireRole(domain.RoleSuperAdmin), userHandler.DeleteUser)
					userRoutes.PUT("/:id/password", userHandler.ChangePassword)
				}
			}

			// --- Media ---
			if mediaHandler != nil {
				admin.GET("/media", mediaHandler.ListMedia)
				admin.GET("/media/:id", mediaHandler.GetMedia)
				admin.POST("/media/upload", mediaHandler.UploadMedia)
				admin.DELETE("/media/:id", mediaHandler.DeleteMedia)
			}

			// --- Menus ---
			if menuHandler != nil {
				admin.GET("/sites/:id/menus", menuHandler.ListMenus)
				admin.POST("/sites/:id/menus", menuHandler.CreateMenu)
				admin.PUT("/menus/:id", menuHandler.UpdateMenu)
				admin.DELETE("/menus/:id", menuHandler.DeleteMenu)
				admin.POST("/menus/:id/items", menuHandler.AddMenuItem)
				admin.PUT("/menu-items/:id", menuHandler.UpdateMenuItem)
				admin.DELETE("/menu-items/:id", menuHandler.DeleteMenuItem)
			}

			// --- Audit Logs (super_admin and admin only) ---
			if auditLogHandler != nil {
				auditRoutes := admin.Group("/audit-logs")
				auditRoutes.Use(middleware.RequireRole(domain.RoleSuperAdmin, domain.RoleAdmin))
				{
					auditRoutes.GET("", auditLogHandler.ListAuditLogs)
				}
			}
		}
	}

	// 404 handler
	r.NoRoute(func(c *gin.Context) {
		util.RespondNotFound(c, "route not found")
	})

	return r
}
