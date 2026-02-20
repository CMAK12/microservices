package storage

import (
	"context"
	"io"
)

func (s *Storage) UploadFile(ctx context.Context, bucket, key string, data io.Reader) error {
	return s.s3.UploadFile(ctx, bucket, key, data)
}
