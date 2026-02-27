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

// UserHandler handles user management endpoints.
type UserHandler struct {
	userService domain.UserService
	validate    *validator.Validate
	logger      *zap.Logger
}

// NewUserHandler creates a new UserHandler.
func NewUserHandler(userService domain.UserService, logger *zap.Logger) *UserHandler {
	return &UserHandler{
		userService: userService,
		validate:    validator.New(),
		logger:      logger,
	}
}

// ListUsers godoc
// GET /api/v1/admin/users
func (h *UserHandler) ListUsers(c *gin.Context) {
	page, _ := strconv.Atoi(c.DefaultQuery("page", "1"))
	perPage, _ := strconv.Atoi(c.DefaultQuery("per_page", "20"))
	search := c.Query("search")

	if page < 1 {
		page = 1
	}
	if perPage < 1 || perPage > 100 {
		perPage = 20
	}

	filter := domain.UserFilter{
		Page:    page,
		PerPage: perPage,
		Search:  search,
	}

	users, total, err := h.userService.List(c.Request.Context(), filter)
	if err != nil {
		h.logger.Error("list users", zap.Error(err))
		util.RespondInternalError(c)
		return
	}

	util.RespondList(c, users, page, perPage, total)
}

// GetUser godoc
// GET /api/v1/admin/users/:id
func (h *UserHandler) GetUser(c *gin.Context) {
	id := c.Param("id")

	user, err := h.userService.GetByID(c.Request.Context(), id)
	if err != nil {
		util.RespondInternalError(c)
		return
	}
	if user == nil {
		util.RespondNotFound(c, "user not found")
		return
	}

	util.RespondSuccess(c, http.StatusOK, user)
}

// CreateUser godoc
// POST /api/v1/admin/users
func (h *UserHandler) CreateUser(c *gin.Context) {
	var req domain.CreateUserRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		util.RespondBadRequest(c, "invalid request body")
		return
	}

	if err := h.validate.Struct(req); err != nil {
		util.RespondBadRequest(c, err.Error())
		return
	}

	user, err := h.userService.Create(c.Request.Context(), &req)
	if err != nil {
		if err.Error() == "email already in use" {
			util.RespondConflict(c, err.Error())
			return
		}
		h.logger.Error("create user", zap.Error(err))
		util.RespondInternalError(c)
		return
	}

	util.RespondCreated(c, user)
}

// UpdateUser godoc
// PUT /api/v1/admin/users/:id
func (h *UserHandler) UpdateUser(c *gin.Context) {
	id := c.Param("id")

	var req domain.UpdateUserRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		util.RespondBadRequest(c, "invalid request body")
		return
	}

	if err := h.validate.Struct(req); err != nil {
		util.RespondBadRequest(c, err.Error())
		return
	}

	user, err := h.userService.Update(c.Request.Context(), id, &req)
	if err != nil {
		if err.Error() == "user not found" {
			util.RespondNotFound(c, err.Error())
			return
		}
		h.logger.Error("update user", zap.String("id", id), zap.Error(err))
		util.RespondInternalError(c)
		return
	}

	util.RespondSuccess(c, http.StatusOK, user)
}

// DeleteUser godoc
// DELETE /api/v1/admin/users/:id
func (h *UserHandler) DeleteUser(c *gin.Context) {
	id := c.Param("id")

	// Prevent self-deletion
	callerID, _ := c.Get("user_id")
	if callerID.(string) == id {
		util.RespondBadRequest(c, "cannot delete your own account")
		return
	}

	if err := h.userService.Delete(c.Request.Context(), id); err != nil {
		if err.Error() == "user not found" {
			util.RespondNotFound(c, err.Error())
			return
		}
		h.logger.Error("delete user", zap.String("id", id), zap.Error(err))
		util.RespondInternalError(c)
		return
	}

	util.RespondNoContent(c)
}

// ChangePassword godoc
// PUT /api/v1/admin/users/:id/password
func (h *UserHandler) ChangePassword(c *gin.Context) {
	id := c.Param("id")

	var req domain.ChangePasswordRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		util.RespondBadRequest(c, "invalid request body")
		return
	}

	if err := h.validate.Struct(req); err != nil {
		util.RespondBadRequest(c, err.Error())
		return
	}

	if err := h.userService.ChangePassword(c.Request.Context(), id, &req); err != nil {
		if err.Error() == "user not found" {
			util.RespondNotFound(c, err.Error())
			return
		}
		if err.Error() == "current password is incorrect" {
			util.RespondBadRequest(c, err.Error())
			return
		}
		h.logger.Error("change password", zap.String("id", id), zap.Error(err))
		util.RespondInternalError(c)
		return
	}

	util.RespondNoContent(c)
}
