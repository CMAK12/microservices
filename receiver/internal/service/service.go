package service

import (
	"context"
	"io"

	"go.uber.org/zap"
)

type (
	Broker interface {
		SendMessage(ctx context.Context, topic, message string) error
	}

	Storage interface {
		UploadFile(ctx context.Context, bucket, key string, data io.Reader) error
	}
)

type Service struct {
	logger     *zap.Logger
	bucketName string
	broker     Broker
	storage    Storage
}

func New(logger *zap.Logger, storage Storage, broker Broker, bucketName string) *Service {
	return &Service{
		logger:     logger,
		bucketName: bucketName,
		broker:     broker,
		storage:    storage,
	}
}
