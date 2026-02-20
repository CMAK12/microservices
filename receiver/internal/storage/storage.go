package storage

import (
	"context"
	"io"
	"receiver/internal/config"

	"go.uber.org/zap"
)

type S3 interface {
	UploadFile(ctx context.Context, bucket, key string, data io.Reader) error
}

type Storage struct {
	logger *zap.Logger
	s3     S3
	cfg    *config.Config
}

func New(logger *zap.Logger, client S3, cfg *config.Config) *Storage {
	return &Storage{
		logger: logger,
		s3:     client,
		cfg:    cfg,
	}
}
