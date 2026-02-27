package service

import (
	"context"
	"fmt"
	"path/filepath"
	"strings"
	"time"

	"github.com/yourusername/landing-cms/api/internal/domain"
	"github.com/yourusername/landing-cms/api/internal/util"
	"go.uber.org/zap"
)

type mediaService struct {
	mediaRepo   domain.MediaRepository
	storageBase string // Base URL for serving files (e.g., https://cdn.example.com)
	logger      *zap.Logger
}

// NewMediaService creates a new media service.
// storageBase is the base URL where uploaded files will be served from.
func NewMediaService(
	mediaRepo domain.MediaRepository,
	storageBase string,
	logger *zap.Logger,
) domain.MediaService {
	return &mediaService{
		mediaRepo:   mediaRepo,
		storageBase: storageBase,
		logger:      logger,
	}
}

func (s *mediaService) GetByID(ctx context.Context, id string) (*domain.Media, error) {
	media, err := s.mediaRepo.FindByID(ctx, id)
	if err != nil {
		return nil, fmt.Errorf("mediaService.GetByID: %w", err)
	}
	return media, nil
}

func (s *mediaService) List(ctx context.Context, page, perPage int) ([]*domain.Media, int, error) {
	media, total, err := s.mediaRepo.FindAll(ctx, page, perPage)
	if err != nil {
		return nil, 0, fmt.Errorf("mediaService.List: %w", err)
	}
	return media, total, nil
}

func (s *mediaService) Upload(ctx context.Context, userID string, fileName string, fileData []byte, mimeType string) (*domain.Media, error) {
	// Generate a unique storage path
	id := util.NewID()
	ext := filepath.Ext(fileName)
	if ext == "" {
		ext = mimeTypeToExt(mimeType)
	}
	storagePath := fmt.Sprintf("uploads/%s/%s%s", time.Now().Format("2006/01"), id, ext)

	// In a real implementation, you would upload fileData to S3/GCS/local storage here.
	// For now, we store the path and construct a URL.
	// TODO: Integrate with actual storage provider (S3, Cloudflare R2, local disk, etc.)
	url := fmt.Sprintf("%s/%s", strings.TrimRight(s.storageBase, "/"), storagePath)

	now := time.Now()
	media := &domain.Media{
		ID:          id,
		UploadedBy:  userID,
		FileName:    fileName,
		FileSize:    int64(len(fileData)),
		MimeType:    mimeType,
		URL:         url,
		StoragePath: storagePath,
		CreatedAt:   now,
	}

	if err := s.mediaRepo.Create(ctx, media); err != nil {
		return nil, fmt.Errorf("mediaService.Upload: %w", err)
	}

	s.logger.Info("media uploaded",
		zap.String("media_id", media.ID),
		zap.String("file_name", fileName),
		zap.Int64("file_size", media.FileSize),
	)

	return media, nil
}

func (s *mediaService) Delete(ctx context.Context, id string) error {
	media, err := s.mediaRepo.FindByID(ctx, id)
	if err != nil {
		return fmt.Errorf("mediaService.Delete: find media: %w", err)
	}
	if media == nil {
		return fmt.Errorf("media not found")
	}

	// TODO: Delete from actual storage provider

	if err := s.mediaRepo.Delete(ctx, id); err != nil {
		return fmt.Errorf("mediaService.Delete: %w", err)
	}

	s.logger.Info("media deleted", zap.String("media_id", id))
	return nil
}

func mimeTypeToExt(mimeType string) string {
	switch mimeType {
	case "image/jpeg":
		return ".jpg"
	case "image/png":
		return ".png"
	case "image/gif":
		return ".gif"
	case "image/webp":
		return ".webp"
	case "image/svg+xml":
		return ".svg"
	case "video/mp4":
		return ".mp4"
	case "video/webm":
		return ".webm"
	case "application/pdf":
		return ".pdf"
	default:
		return ""
	}
}
