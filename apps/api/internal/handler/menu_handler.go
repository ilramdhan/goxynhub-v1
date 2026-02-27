package handler

import (
	"net/http"

	"github.com/gin-gonic/gin"
	"github.com/go-playground/validator/v10"
	"github.com/yourusername/landing-cms/api/internal/domain"
	"github.com/yourusername/landing-cms/api/internal/util"
	"go.uber.org/zap"
)

// MenuHandler handles menu management endpoints.
type MenuHandler struct {
	menuService domain.MenuService
	validate    *validator.Validate
	logger      *zap.Logger
}

// NewMenuHandler creates a new MenuHandler.
func NewMenuHandler(menuService domain.MenuService, logger *zap.Logger) *MenuHandler {
	return &MenuHandler{
		menuService: menuService,
		validate:    validator.New(),
		logger:      logger,
	}
}

// ListMenus godoc
// GET /api/v1/admin/sites/:id/menus
func (h *MenuHandler) ListMenus(c *gin.Context) {
	siteID := c.Param("id")

	menus, err := h.menuService.GetBySiteID(c.Request.Context(), siteID)
	if err != nil {
		h.logger.Error("list menus", zap.String("site_id", siteID), zap.Error(err))
		util.RespondInternalError(c)
		return
	}

	util.RespondSuccess(c, http.StatusOK, menus)
}

// CreateMenu godoc
// POST /api/v1/admin/sites/:id/menus
func (h *MenuHandler) CreateMenu(c *gin.Context) {
	siteID := c.Param("id")

	var req struct {
		Name     string `json:"name" validate:"required,min=1,max=100"`
		Location string `json:"location" validate:"required,oneof=header footer sidebar"`
	}

	if err := c.ShouldBindJSON(&req); err != nil {
		util.RespondBadRequest(c, "invalid request body")
		return
	}

	if err := h.validate.Struct(req); err != nil {
		util.RespondBadRequest(c, err.Error())
		return
	}

	menu, err := h.menuService.Create(c.Request.Context(), siteID, req.Name, req.Location)
	if err != nil {
		h.logger.Error("create menu", zap.String("site_id", siteID), zap.Error(err))
		util.RespondInternalError(c)
		return
	}

	util.RespondCreated(c, menu)
}

// UpdateMenu godoc
// PUT /api/v1/admin/menus/:id
func (h *MenuHandler) UpdateMenu(c *gin.Context) {
	id := c.Param("id")

	var req struct {
		Name     string `json:"name" validate:"required,min=1,max=100"`
		Location string `json:"location" validate:"required,oneof=header footer sidebar"`
		IsActive bool   `json:"is_active"`
	}

	if err := c.ShouldBindJSON(&req); err != nil {
		util.RespondBadRequest(c, "invalid request body")
		return
	}

	if err := h.validate.Struct(req); err != nil {
		util.RespondBadRequest(c, err.Error())
		return
	}

	menu, err := h.menuService.Update(c.Request.Context(), id, req.Name, req.Location, req.IsActive)
	if err != nil {
		if err.Error() == "menu not found" {
			util.RespondNotFound(c, err.Error())
			return
		}
		h.logger.Error("update menu", zap.String("id", id), zap.Error(err))
		util.RespondInternalError(c)
		return
	}

	util.RespondSuccess(c, http.StatusOK, menu)
}

// DeleteMenu godoc
// DELETE /api/v1/admin/menus/:id
func (h *MenuHandler) DeleteMenu(c *gin.Context) {
	id := c.Param("id")

	if err := h.menuService.Delete(c.Request.Context(), id); err != nil {
		if err.Error() == "menu not found" {
			util.RespondNotFound(c, err.Error())
			return
		}
		h.logger.Error("delete menu", zap.String("id", id), zap.Error(err))
		util.RespondInternalError(c)
		return
	}

	util.RespondNoContent(c)
}

// AddMenuItem godoc
// POST /api/v1/admin/menus/:id/items
func (h *MenuHandler) AddMenuItem(c *gin.Context) {
	menuID := c.Param("id")

	var item domain.MenuItem
	if err := c.ShouldBindJSON(&item); err != nil {
		util.RespondBadRequest(c, "invalid request body")
		return
	}

	created, err := h.menuService.AddItem(c.Request.Context(), menuID, &item)
	if err != nil {
		if err.Error() == "menu not found" {
			util.RespondNotFound(c, err.Error())
			return
		}
		h.logger.Error("add menu item", zap.String("menu_id", menuID), zap.Error(err))
		util.RespondInternalError(c)
		return
	}

	util.RespondCreated(c, created)
}

// UpdateMenuItem godoc
// PUT /api/v1/admin/menu-items/:id
func (h *MenuHandler) UpdateMenuItem(c *gin.Context) {
	id := c.Param("id")

	var item domain.MenuItem
	if err := c.ShouldBindJSON(&item); err != nil {
		util.RespondBadRequest(c, "invalid request body")
		return
	}

	updated, err := h.menuService.UpdateItem(c.Request.Context(), id, &item)
	if err != nil {
		if err.Error() == "menu item not found" {
			util.RespondNotFound(c, err.Error())
			return
		}
		h.logger.Error("update menu item", zap.String("id", id), zap.Error(err))
		util.RespondInternalError(c)
		return
	}

	util.RespondSuccess(c, http.StatusOK, updated)
}

// DeleteMenuItem godoc
// DELETE /api/v1/admin/menu-items/:id
func (h *MenuHandler) DeleteMenuItem(c *gin.Context) {
	id := c.Param("id")

	if err := h.menuService.DeleteItem(c.Request.Context(), id); err != nil {
		if err.Error() == "menu item not found" {
			util.RespondNotFound(c, err.Error())
			return
		}
		h.logger.Error("delete menu item", zap.String("id", id), zap.Error(err))
		util.RespondInternalError(c)
		return
	}

	util.RespondNoContent(c)
}
