package storage

import (
	"context"
	"io"
)

type S3 interface {
	GetFile(ctx context.Context, bucket, key string) (io.ReadCloser, string, error)
	UploadFile(ctx context.Context, bucket, key string, data io.Reader) error
}

type Storage struct {
	s3 S3
}

func New(s3 S3) *Storage {
	return &Storage{
		s3: s3,
	}
}

func (s *Storage) GetImage(ctx context.Context, bucket, key string) (io.ReadCloser, string, error) {
	return s.s3.GetFile(ctx, bucket, key)
}

func (s *Storage) UploadImage(ctx context.Context, bucket, key string, data io.ReadCloser) error {
	defer data.Close()
	if err := s.s3.UploadFile(ctx, bucket, key, data); err != nil {
		return err
	}

	return nil
}
