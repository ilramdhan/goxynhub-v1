package handler

import (
	"fmt"
	"io"
	"net/http"
	"strconv"

	"github.com/gin-gonic/gin"
	"github.com/yourusername/landing-cms/api/internal/domain"
	"github.com/yourusername/landing-cms/api/internal/util"
	"go.uber.org/zap"
)

// MediaHandler handles media upload and management endpoints.
type MediaHandler struct {
	mediaService domain.MediaService
	logger       *zap.Logger
}

// NewMediaHandler creates a new MediaHandler.
func NewMediaHandler(mediaService domain.MediaService, logger *zap.Logger) *MediaHandler {
	return &MediaHandler{
		mediaService: mediaService,
		logger:       logger,
	}
}

// ListMedia godoc
// GET /api/v1/admin/media
func (h *MediaHandler) ListMedia(c *gin.Context) {
	page, _ := strconv.Atoi(c.DefaultQuery("page", "1"))
	perPage, _ := strconv.Atoi(c.DefaultQuery("per_page", "24"))

	if page < 1 {
		page = 1
	}
	if perPage < 1 || perPage > 100 {
		perPage = 24
	}

	media, total, err := h.mediaService.List(c.Request.Context(), page, perPage)
	if err != nil {
		h.logger.Error("list media", zap.Error(err))
		util.RespondInternalError(c)
		return
	}

	util.RespondList(c, media, page, perPage, total)
}

// GetMedia godoc
// GET /api/v1/admin/media/:id
func (h *MediaHandler) GetMedia(c *gin.Context) {
	id := c.Param("id")

	media, err := h.mediaService.GetByID(c.Request.Context(), id)
	if err != nil {
		util.RespondInternalError(c)
		return
	}
	if media == nil {
		util.RespondNotFound(c, "media not found")
		return
	}

	util.RespondSuccess(c, http.StatusOK, media)
}

// UploadMedia godoc
// POST /api/v1/admin/media/upload
func (h *MediaHandler) UploadMedia(c *gin.Context) {
	userID, _ := c.Get("user_id")

	file, header, err := c.Request.FormFile("file")
	if err != nil {
		util.RespondBadRequest(c, "file is required")
		return
	}
	defer file.Close()

	// Read file data
	fileData, err := io.ReadAll(file)
	if err != nil {
		util.RespondBadRequest(c, "failed to read file")
		return
	}

	// Validate file size (max 10MB)
	if len(fileData) > 10*1024*1024 {
		util.RespondBadRequest(c, "file size exceeds 10MB limit")
		return
	}

	// Detect MIME type
	mimeType := header.Header.Get("Content-Type")
	if mimeType == "" {
		mimeType = http.DetectContentType(fileData)
	}

	// Validate allowed types
	allowedTypes := map[string]bool{
		"image/jpeg":      true,
		"image/png":       true,
		"image/gif":       true,
		"image/webp":      true,
		"image/svg+xml":   true,
		"video/mp4":       true,
		"video/webm":      true,
		"application/pdf": true,
	}
	if !allowedTypes[mimeType] {
		util.RespondBadRequest(c, fmt.Sprintf("file type '%s' is not allowed", mimeType))
		return
	}

	media, err := h.mediaService.Upload(
		c.Request.Context(),
		userID.(string),
		header.Filename,
		fileData,
		mimeType,
	)
	if err != nil {
		h.logger.Error("upload media", zap.Error(err))
		util.RespondInternalError(c)
		return
	}

	util.RespondCreated(c, media)
}

// DeleteMedia godoc
// DELETE /api/v1/admin/media/:id
func (h *MediaHandler) DeleteMedia(c *gin.Context) {
	id := c.Param("id")

	if err := h.mediaService.Delete(c.Request.Context(), id); err != nil {
		if err.Error() == "media not found" {
			util.RespondNotFound(c, err.Error())
			return
		}
		h.logger.Error("delete media", zap.String("id", id), zap.Error(err))
		util.RespondInternalError(c)
		return
	}

	util.RespondNoContent(c)
}
