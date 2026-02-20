package service

import (
	"context"
	"fmt"
	"mime/multipart"

	"github.com/google/uuid"
	"go.uber.org/zap"
)

func (s *Service) UploadFile(file multipart.File, header *multipart.FileHeader) error {
	filename := fmt.Sprintf("%s_%s", uuid.NewString(), header.Filename)

	if err := s.storage.UploadFile(context.Background(), s.bucketName, filename, file); err != nil {
		s.logger.Error("Failed to upload file", zap.Error(err))
		return err
	}

	if err := s.broker.SendMessage(context.Background(), "file-uploads", filename); err != nil {
		s.logger.Error("Failed to send message to broker", zap.Error(err))
		return err
	}

	return nil
}
