package handler

import (
	"net/http"
	"strconv"

	"github.com/gin-gonic/gin"
	"github.com/go-playground/validator/v10"
	"github.com/yourusername/landing-cms/api/internal/domain"
	"github.com/yourusername/landing-cms/api/internal/util"
	"go.uber.org/zap"
)

// SiteHandler handles site-related endpoints.
type SiteHandler struct {
	siteService     domain.SiteService
	settingsService domain.SiteSettingsService
	validate        *validator.Validate
	logger          *zap.Logger
}

// NewSiteHandler creates a new SiteHandler.
func NewSiteHandler(
	siteService domain.SiteService,
	settingsService domain.SiteSettingsService,
	logger *zap.Logger,
) *SiteHandler {
	return &SiteHandler{
		siteService:     siteService,
		settingsService: settingsService,
		validate:        validator.New(),
		logger:          logger,
	}
}

// GetPublicSite godoc
// GET /api/v1/sites/:slug
func (h *SiteHandler) GetPublicSite(c *gin.Context) {
	slug := c.Param("slug")
	if slug == "" {
		util.RespondBadRequest(c, "slug is required")
		return
	}

	site, err := h.siteService.GetFullSite(c.Request.Context(), slug)
	if err != nil {
		h.logger.Error("get public site", zap.String("slug", slug), zap.Error(err))
		util.RespondInternalError(c)
		return
	}

	if site == nil || !site.IsActive {
		util.RespondNotFound(c, "site not found")
		return
	}

	util.RespondSuccess(c, http.StatusOK, site)
}

// GetPublicSiteSettings godoc
// GET /api/v1/sites/:slug/settings
func (h *SiteHandler) GetPublicSiteSettings(c *gin.Context) {
	slug := c.Param("slug")

	site, err := h.siteService.GetBySlug(c.Request.Context(), slug)
	if err != nil || site == nil || !site.IsActive {
		util.RespondNotFound(c, "site not found")
		return
	}

	settings, err := h.settingsService.GetBySiteID(c.Request.Context(), site.ID)
	if err != nil {
		util.RespondInternalError(c)
		return
	}

	util.RespondSuccess(c, http.StatusOK, settings)
}

// --- Admin Handlers ---

// ListSites godoc
// GET /api/v1/admin/sites
func (h *SiteHandler) ListSites(c *gin.Context) {
	page, _ := strconv.Atoi(c.DefaultQuery("page", "1"))
	perPage, _ := strconv.Atoi(c.DefaultQuery("per_page", "20"))
	search := c.Query("search")

	if page < 1 {
		page = 1
	}
	if perPage < 1 || perPage > 100 {
		perPage = 20
	}

	filter := domain.SiteFilter{
		Page:    page,
		PerPage: perPage,
		Search:  search,
	}

	sites, total, err := h.siteService.List(c.Request.Context(), filter)
	if err != nil {
		h.logger.Error("list sites", zap.Error(err))
		util.RespondInternalError(c)
		return
	}

	util.RespondList(c, sites, page, perPage, total)
}

// GetSite godoc
// GET /api/v1/admin/sites/:id
func (h *SiteHandler) GetSite(c *gin.Context) {
	id := c.Param("id")

	site, err := h.siteService.GetByID(c.Request.Context(), id)
	if err != nil {
		util.RespondInternalError(c)
		return
	}
	if site == nil {
		util.RespondNotFound(c, "site not found")
		return
	}

	util.RespondSuccess(c, http.StatusOK, site)
}

// CreateSite godoc
// POST /api/v1/admin/sites
func (h *SiteHandler) CreateSite(c *gin.Context) {
	var req domain.CreateSiteRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		util.RespondBadRequest(c, "invalid request body")
		return
	}

	if err := h.validate.Struct(req); err != nil {
		util.RespondBadRequest(c, err.Error())
		return
	}

	// Get user ID from context (set by auth middleware)
	userID, _ := c.Get("user_id")

	site, err := h.siteService.Create(c.Request.Context(), &req, userID.(string))
	if err != nil {
		if err.Error() == "slug '"+req.Slug+"' is already taken" {
			util.RespondConflict(c, err.Error())
			return
		}
		h.logger.Error("create site", zap.Error(err))
		util.RespondInternalError(c)
		return
	}

	util.RespondCreated(c, site)
}

// UpdateSite godoc
// PUT /api/v1/admin/sites/:id
func (h *SiteHandler) UpdateSite(c *gin.Context) {
	id := c.Param("id")

	var req domain.UpdateSiteRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		util.RespondBadRequest(c, "invalid request body")
		return
	}

	if err := h.validate.Struct(req); err != nil {
		util.RespondBadRequest(c, err.Error())
		return
	}

	site, err := h.siteService.Update(c.Request.Context(), id, &req)
	if err != nil {
		if err.Error() == "site not found" {
			util.RespondNotFound(c, err.Error())
			return
		}
		h.logger.Error("update site", zap.String("id", id), zap.Error(err))
		util.RespondInternalError(c)
		return
	}

	util.RespondSuccess(c, http.StatusOK, site)
}

// DeleteSite godoc
// DELETE /api/v1/admin/sites/:id
func (h *SiteHandler) DeleteSite(c *gin.Context) {
	id := c.Param("id")

	if err := h.siteService.Delete(c.Request.Context(), id); err != nil {
		if err.Error() == "site not found" {
			util.RespondNotFound(c, err.Error())
			return
		}
		h.logger.Error("delete site", zap.String("id", id), zap.Error(err))
		util.RespondInternalError(c)
		return
	}

	util.RespondNoContent(c)
}

// GetSiteSettings godoc
// GET /api/v1/admin/sites/:id/settings
func (h *SiteHandler) GetSiteSettings(c *gin.Context) {
	siteID := c.Param("id")

	settings, err := h.settingsService.GetBySiteID(c.Request.Context(), siteID)
	if err != nil {
		util.RespondInternalError(c)
		return
	}

	util.RespondSuccess(c, http.StatusOK, settings)
}

// UpdateSiteSettings godoc
// PUT /api/v1/admin/sites/:id/settings
func (h *SiteHandler) UpdateSiteSettings(c *gin.Context) {
	siteID := c.Param("id")

	var req domain.UpdateSiteSettingsRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		util.RespondBadRequest(c, "invalid request body")
		return
	}

	if err := h.validate.Struct(req); err != nil {
		util.RespondBadRequest(c, err.Error())
		return
	}

	settings, err := h.settingsService.Update(c.Request.Context(), siteID, &req)
	if err != nil {
		if err.Error() == "site not found" {
			util.RespondNotFound(c, err.Error())
			return
		}
		h.logger.Error("update site settings", zap.String("site_id", siteID), zap.Error(err))
		util.RespondInternalError(c)
		return
	}

	util.RespondSuccess(c, http.StatusOK, settings)
}
