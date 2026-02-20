package storage

import (
	"context"
	"io"
)

type S3 interface {
	GetFile(ctx context.Context, bucket, key string) (io.Reader, string, error)
	UploadFile(ctx context.Context, bucket, key string, data io.Reader) error
}
