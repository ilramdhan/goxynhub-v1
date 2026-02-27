package main

import (
	"context"
	"fmt"
	"net/http"
	"os"
	"os/signal"
	"syscall"
	"time"

	"github.com/yourusername/landing-cms/api/internal/config"
	"github.com/yourusername/landing-cms/api/internal/database"
	"github.com/yourusername/landing-cms/api/internal/handler"
	"github.com/yourusername/landing-cms/api/internal/repository"
	"github.com/yourusername/landing-cms/api/internal/service"
	"github.com/yourusername/landing-cms/api/internal/util"
	"go.uber.org/zap"
	"go.uber.org/zap/zapcore"
)

func main() {
	// Load configuration
	cfg, err := config.Load()
	if err != nil {
		fmt.Fprintf(os.Stderr, "failed to load config: %v\n", err)
		os.Exit(1)
	}

	// Initialize logger
	logger, err := newLogger(cfg)
	if err != nil {
		fmt.Fprintf(os.Stderr, "failed to initialize logger: %v\n", err)
		os.Exit(1)
	}
	defer logger.Sync()

	logger.Info("starting server",
		zap.String("env", cfg.App.Env),
		zap.String("port", cfg.App.Port),
	)

	// Initialize database
	ctx := context.Background()
	db, err := database.NewPool(ctx, cfg.Database, logger)
	if err != nil {
		logger.Fatal("failed to connect to database", zap.Error(err))
	}
	defer db.Close()

	// Initialize JWT manager
	jwtManager := util.NewJWTManager(
		cfg.JWT.AccessSecret,
		cfg.JWT.RefreshSecret,
		cfg.JWT.AccessExpiry,
		cfg.JWT.RefreshExpiry,
	)

	// Initialize repositories
	userRepo := repository.NewUserRepository(db)
	refreshTokenRepo := repository.NewRefreshTokenRepository(db)
	siteRepo := repository.NewSiteRepository(db)
	siteSettingsRepo := repository.NewSiteSettingsRepository(db)
	sectionRepo := repository.NewSectionRepository(db)
	sectionItemRepo := repository.NewSectionItemRepository(db)
	menuRepo := repository.NewMenuRepository(db)
	menuItemRepo := repository.NewMenuItemRepository(db)
	mediaRepo := repository.NewMediaRepository(db)
	auditLogRepo := repository.NewAuditLogRepository(db)

	// Storage base URL for media files
	storageBase := cfg.App.StorageBaseURL
	if storageBase == "" {
		storageBase = fmt.Sprintf("http://localhost:%s/uploads", cfg.App.Port)
	}

	// Initialize services
	authSvc := service.NewAuthService(userRepo, refreshTokenRepo, jwtManager, cfg.Security.BcryptCost, logger)
	userSvc := service.NewUserService(userRepo, cfg.Security.BcryptCost, logger)
	siteSvc := service.NewSiteService(siteRepo, siteSettingsRepo, sectionRepo, sectionItemRepo, menuRepo, logger)
	siteSettingsSvc := service.NewSiteSettingsService(siteSettingsRepo, siteRepo, logger)
	sectionSvc := service.NewSectionService(sectionRepo, siteRepo, logger)
	sectionItemSvc := service.NewSectionItemService(sectionItemRepo, sectionRepo, logger)
	mediaSvc := service.NewMediaService(mediaRepo, storageBase, logger)
	menuSvc := service.NewMenuService(menuRepo, menuItemRepo, logger)
	auditLogSvc := service.NewAuditLogService(auditLogRepo, logger)

	// Initialize router
	router := handler.NewRouter(handler.RouterDeps{
		Config:              cfg,
		Logger:              logger,
		JWTManager:          jwtManager,
		AuthService:         authSvc,
		UserService:         userSvc,
		SiteService:         siteSvc,
		SiteSettingsService: siteSettingsSvc,
		SectionService:      sectionSvc,
		SectionItemService:  sectionItemSvc,
		MediaService:        mediaSvc,
		MenuService:         menuSvc,
		AuditLogService:     auditLogSvc,
	})

	// Create HTTP server
	srv := &http.Server{
		Addr:         ":" + cfg.App.Port,
		Handler:      router,
		ReadTimeout:  15 * time.Second,
		WriteTimeout: 15 * time.Second,
		IdleTimeout:  60 * time.Second,
	}

	// Start server in goroutine
	go func() {
		logger.Info("server listening", zap.String("addr", srv.Addr))
		if err := srv.ListenAndServe(); err != nil && err != http.ErrServerClosed {
			logger.Fatal("server error", zap.Error(err))
		}
	}()

	// Graceful shutdown
	quit := make(chan os.Signal, 1)
	signal.Notify(quit, syscall.SIGINT, syscall.SIGTERM)
	<-quit

	logger.Info("shutting down server...")

	shutdownCtx, cancel := context.WithTimeout(context.Background(), 30*time.Second)
	defer cancel()

	if err := srv.Shutdown(shutdownCtx); err != nil {
		logger.Error("server forced to shutdown", zap.Error(err))
	}

	logger.Info("server stopped")
}

func newLogger(cfg *config.Config) (*zap.Logger, error) {
	var zapCfg zap.Config

	if cfg.IsDevelopment() {
		zapCfg = zap.NewDevelopmentConfig()
		zapCfg.EncoderConfig.EncodeLevel = zapcore.CapitalColorLevelEncoder
	} else {
		zapCfg = zap.NewProductionConfig()
	}

	switch cfg.Log.Level {
	case "debug":
		zapCfg.Level = zap.NewAtomicLevelAt(zap.DebugLevel)
	case "warn":
		zapCfg.Level = zap.NewAtomicLevelAt(zap.WarnLevel)
	case "error":
		zapCfg.Level = zap.NewAtomicLevelAt(zap.ErrorLevel)
	default:
		zapCfg.Level = zap.NewAtomicLevelAt(zap.InfoLevel)
	}

	return zapCfg.Build()
}
