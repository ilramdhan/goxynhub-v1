package handler

import (
	"net/http"
	"time"

	"github.com/gin-gonic/gin"
	"github.com/go-playground/validator/v10"
	"github.com/yourusername/landing-cms/api/internal/config"
	"github.com/yourusername/landing-cms/api/internal/domain"
	"github.com/yourusername/landing-cms/api/internal/middleware"
	"github.com/yourusername/landing-cms/api/internal/util"
	"go.uber.org/zap"
)

// AuthHandler handles authentication endpoints.
type AuthHandler struct {
	authService domain.AuthService
	cfg         *config.Config
	validate    *validator.Validate
	logger      *zap.Logger
}

// NewAuthHandler creates a new AuthHandler.
func NewAuthHandler(authService domain.AuthService, cfg *config.Config, logger *zap.Logger) *AuthHandler {
	return &AuthHandler{
		authService: authService,
		cfg:         cfg,
		validate:    validator.New(),
		logger:      logger,
	}
}

// Login godoc
// POST /api/v1/auth/login
func (h *AuthHandler) Login(c *gin.Context) {
	var req domain.LoginRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		util.RespondBadRequest(c, "invalid request body")
		return
	}

	if err := h.validate.Struct(req); err != nil {
		util.RespondBadRequest(c, err.Error())
		return
	}

	userAgent := c.GetHeader("User-Agent")
	ipAddress := c.ClientIP()

	resp, refreshToken, err := h.authService.Login(c.Request.Context(), &req, userAgent, ipAddress)
	if err != nil {
		h.logger.Warn("login failed", zap.String("email", req.Email), zap.Error(err))
		util.RespondUnauthorized(c, "invalid email or password")
		return
	}

	// Set refresh token as HttpOnly cookie
	h.setRefreshTokenCookie(c, refreshToken)

	util.RespondSuccess(c, http.StatusOK, resp)
}

// Refresh godoc
// POST /api/v1/auth/refresh
func (h *AuthHandler) Refresh(c *gin.Context) {
	refreshToken, err := c.Cookie("refresh_token")
	if err != nil || refreshToken == "" {
		util.RespondUnauthorized(c, "refresh token not found")
		return
	}

	userAgent := c.GetHeader("User-Agent")
	ipAddress := c.ClientIP()

	resp, newRefreshToken, err := h.authService.RefreshToken(c.Request.Context(), refreshToken, userAgent, ipAddress)
	if err != nil {
		h.logger.Warn("token refresh failed", zap.Error(err))
		h.clearRefreshTokenCookie(c)
		util.RespondUnauthorized(c, "invalid or expired refresh token")
		return
	}

	h.setRefreshTokenCookie(c, newRefreshToken)
	util.RespondSuccess(c, http.StatusOK, resp)
}

// Logout godoc
// POST /api/v1/auth/logout
func (h *AuthHandler) Logout(c *gin.Context) {
	refreshToken, _ := c.Cookie("refresh_token")

	if refreshToken != "" {
		if err := h.authService.Logout(c.Request.Context(), refreshToken); err != nil {
			h.logger.Warn("logout error", zap.Error(err))
		}
	}

	h.clearRefreshTokenCookie(c)
	util.RespondNoContent(c)
}

// Me godoc
// GET /api/v1/auth/me
func (h *AuthHandler) Me(c *gin.Context) {
	userID := middleware.GetUserID(c)
	if userID == "" {
		util.RespondUnauthorized(c, "not authenticated")
		return
	}

	user, err := h.authService.GetCurrentUser(c.Request.Context(), userID)
	if err != nil {
		util.RespondNotFound(c, "user not found")
		return
	}

	util.RespondSuccess(c, http.StatusOK, user)
}

func (h *AuthHandler) setRefreshTokenCookie(c *gin.Context, token string) {
	sameSite := http.SameSiteLaxMode
	if h.cfg.Security.CookieSameSite == "strict" {
		sameSite = http.SameSiteStrictMode
	} else if h.cfg.Security.CookieSameSite == "none" {
		sameSite = http.SameSiteNoneMode
	}

	c.SetSameSite(sameSite)
	c.SetCookie(
		"refresh_token",
		token,
		int((7 * 24 * time.Hour).Seconds()),
		"/api/v1/auth",
		h.cfg.Security.CookieDomain,
		h.cfg.Security.CookieSecure,
		true, // HttpOnly
	)
}

func (h *AuthHandler) clearRefreshTokenCookie(c *gin.Context) {
	c.SetCookie(
		"refresh_token",
		"",
		-1,
		"/api/v1/auth",
		h.cfg.Security.CookieDomain,
		h.cfg.Security.CookieSecure,
		true,
	)
}
