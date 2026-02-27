package handler

import (
	"net/http"

	"github.com/gin-gonic/gin"
	"github.com/go-playground/validator/v10"
	"github.com/yourusername/landing-cms/api/internal/domain"
	"github.com/yourusername/landing-cms/api/internal/util"
	"go.uber.org/zap"
)

// SectionHandler handles section-related endpoints.
type SectionHandler struct {
	sectionService     domain.SectionService
	sectionItemService domain.SectionItemService
	validate           *validator.Validate
	logger             *zap.Logger
}

// NewSectionHandler creates a new SectionHandler.
func NewSectionHandler(
	sectionService domain.SectionService,
	sectionItemService domain.SectionItemService,
	logger *zap.Logger,
) *SectionHandler {
	return &SectionHandler{
		sectionService:     sectionService,
		sectionItemService: sectionItemService,
		validate:           validator.New(),
		logger:             logger,
	}
}

// ListSections godoc
// GET /api/v1/admin/sites/:id/sections
func (h *SectionHandler) ListSections(c *gin.Context) {
	siteID := c.Param("id")

	filter := domain.SectionFilter{
		SiteID: siteID,
	}

	sections, err := h.sectionService.ListBySite(c.Request.Context(), filter)
	if err != nil {
		h.logger.Error("list sections", zap.String("site_id", siteID), zap.Error(err))
		util.RespondInternalError(c)
		return
	}

	util.RespondSuccess(c, http.StatusOK, sections)
}

// GetSection godoc
// GET /api/v1/admin/sections/:id
func (h *SectionHandler) GetSection(c *gin.Context) {
	id := c.Param("id")

	section, err := h.sectionService.GetByID(c.Request.Context(), id)
	if err != nil {
		util.RespondInternalError(c)
		return
	}
	if section == nil {
		util.RespondNotFound(c, "section not found")
		return
	}

	util.RespondSuccess(c, http.StatusOK, section)
}

// CreateSection godoc
// POST /api/v1/admin/sites/:id/sections
func (h *SectionHandler) CreateSection(c *gin.Context) {
	siteID := c.Param("id")

	var req domain.CreateSectionRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		util.RespondBadRequest(c, "invalid request body")
		return
	}

	if err := h.validate.Struct(req); err != nil {
		util.RespondBadRequest(c, err.Error())
		return
	}

	section, err := h.sectionService.Create(c.Request.Context(), siteID, &req)
	if err != nil {
		if err.Error() == "site not found" {
			util.RespondNotFound(c, err.Error())
			return
		}
		h.logger.Error("create section", zap.String("site_id", siteID), zap.Error(err))
		util.RespondInternalError(c)
		return
	}

	util.RespondCreated(c, section)
}

// UpdateSection godoc
// PUT /api/v1/admin/sections/:id
func (h *SectionHandler) UpdateSection(c *gin.Context) {
	id := c.Param("id")

	var req domain.UpdateSectionRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		util.RespondBadRequest(c, "invalid request body")
		return
	}

	if err := h.validate.Struct(req); err != nil {
		util.RespondBadRequest(c, err.Error())
		return
	}

	section, err := h.sectionService.Update(c.Request.Context(), id, &req)
	if err != nil {
		if err.Error() == "section not found" {
			util.RespondNotFound(c, err.Error())
			return
		}
		h.logger.Error("update section", zap.String("id", id), zap.Error(err))
		util.RespondInternalError(c)
		return
	}

	util.RespondSuccess(c, http.StatusOK, section)
}

// DeleteSection godoc
// DELETE /api/v1/admin/sections/:id
func (h *SectionHandler) DeleteSection(c *gin.Context) {
	id := c.Param("id")

	if err := h.sectionService.Delete(c.Request.Context(), id); err != nil {
		if err.Error() == "section not found" {
			util.RespondNotFound(c, err.Error())
			return
		}
		h.logger.Error("delete section", zap.String("id", id), zap.Error(err))
		util.RespondInternalError(c)
		return
	}

	util.RespondNoContent(c)
}

// ReorderSections godoc
// PUT /api/v1/admin/sections/reorder
func (h *SectionHandler) ReorderSections(c *gin.Context) {
	var req domain.ReorderSectionsRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		util.RespondBadRequest(c, "invalid request body")
		return
	}

	if err := h.validate.Struct(req); err != nil {
		util.RespondBadRequest(c, err.Error())
		return
	}

	if err := h.sectionService.Reorder(c.Request.Context(), &req); err != nil {
		h.logger.Error("reorder sections", zap.Error(err))
		util.RespondInternalError(c)
		return
	}

	util.RespondNoContent(c)
}

// --- Section Items ---

// ListSectionItems godoc
// GET /api/v1/admin/sections/:id/items
func (h *SectionHandler) ListSectionItems(c *gin.Context) {
	sectionID := c.Param("id")

	items, err := h.sectionItemService.ListBySection(c.Request.Context(), sectionID)
	if err != nil {
		h.logger.Error("list section items", zap.String("section_id", sectionID), zap.Error(err))
		util.RespondInternalError(c)
		return
	}

	util.RespondSuccess(c, http.StatusOK, items)
}

// CreateSectionItem godoc
// POST /api/v1/admin/sections/:id/items
func (h *SectionHandler) CreateSectionItem(c *gin.Context) {
	sectionID := c.Param("id")

	var req domain.CreateSectionItemRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		util.RespondBadRequest(c, "invalid request body")
		return
	}

	if err := h.validate.Struct(req); err != nil {
		util.RespondBadRequest(c, err.Error())
		return
	}

	item, err := h.sectionItemService.Create(c.Request.Context(), sectionID, &req)
	if err != nil {
		if err.Error() == "section not found" {
			util.RespondNotFound(c, err.Error())
			return
		}
		h.logger.Error("create section item", zap.String("section_id", sectionID), zap.Error(err))
		util.RespondInternalError(c)
		return
	}

	util.RespondCreated(c, item)
}

// UpdateSectionItem godoc
// PUT /api/v1/admin/items/:id
func (h *SectionHandler) UpdateSectionItem(c *gin.Context) {
	id := c.Param("id")

	var req domain.UpdateSectionItemRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		util.RespondBadRequest(c, "invalid request body")
		return
	}

	if err := h.validate.Struct(req); err != nil {
		util.RespondBadRequest(c, err.Error())
		return
	}

	item, err := h.sectionItemService.Update(c.Request.Context(), id, &req)
	if err != nil {
		if err.Error() == "section item not found" {
			util.RespondNotFound(c, err.Error())
			return
		}
		h.logger.Error("update section item", zap.String("id", id), zap.Error(err))
		util.RespondInternalError(c)
		return
	}

	util.RespondSuccess(c, http.StatusOK, item)
}

// DeleteSectionItem godoc
// DELETE /api/v1/admin/items/:id
func (h *SectionHandler) DeleteSectionItem(c *gin.Context) {
	id := c.Param("id")

	if err := h.sectionItemService.Delete(c.Request.Context(), id); err != nil {
		if err.Error() == "section item not found" {
			util.RespondNotFound(c, err.Error())
			return
		}
		h.logger.Error("delete section item", zap.String("id", id), zap.Error(err))
		util.RespondInternalError(c)
		return
	}

	util.RespondNoContent(c)
}
