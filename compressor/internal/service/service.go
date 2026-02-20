package service

import (
	"compressor/pkg/compressor/jpeg"
	"compressor/pkg/compressor/png"
	"context"
	"io"

	"go.uber.org/zap"
)

var (
	MIMETypeJPEG string = "image/jpeg"
	MIMETypePNG  string = "image/png"
)

type Storage interface {
	GetImage(ctx context.Context, bucket, imageURL string) (io.ReadCloser, string, error)
	UploadImage(ctx context.Context, bucket, key string, data io.ReadCloser) error
}

type Service struct {
	logger  *zap.Logger
	bucket  string
	storage Storage
	jpeg    *jpeg.JPEGCompressor
	png     *png.PNGCompressor
}

func New(logger *zap.Logger, storage Storage, bucketName string) *Service {
	return &Service{
		logger:  logger,
		bucket:  bucketName,
		storage: storage,
		jpeg:    jpeg.New(),
		png:     png.New(),
	}
}

func (s *Service) CompressImage(ctx context.Context, imageURL string) error {
	img, mime, err := s.storage.GetImage(ctx, s.bucket, imageURL)
	if err != nil {
		s.logger.Error("Failed to get image", zap.String("url", imageURL), zap.Error(err))
		return err
	}

	var compressedImg io.ReadCloser

	switch mime {
	case MIMETypeJPEG:
		// Compress JPEG image
		s.logger.Info("Compressing JPEG image", zap.String("url", imageURL))
		var err error
		compressedImg, err = s.jpeg.Compress(img)
		if err != nil {
			s.logger.Error("Failed to compress JPEG image", zap.String("url", imageURL), zap.Error(err))
			return err
		}
	case MIMETypePNG:
		// Compress PNG image
		s.logger.Info("Compressing PNG image", zap.String("url", imageURL))
		var err error
		compressedImg, err = s.png.Compress(img)
		if err != nil {
			s.logger.Error("Failed to compress PNG image", zap.String("url", imageURL), zap.Error(err))
			return err
		}
	default:
		s.logger.Warn("Unsupported MIME type", zap.String("mime", string(mime)), zap.String("url", imageURL))
		return nil
	}

	// For demonstration, we will just upload the compressed image to a new location
	key := "compressed_" + imageURL // This is just an example, you should generate a proper key
	if err := s.storage.UploadImage(ctx, s.bucket, key, compressedImg); err != nil {
		s.logger.Error("Failed to upload compressed image", zap.String("url", imageURL), zap.Error(err))
		return err
	}

	return nil
}
