package storage

import (
	"context"
	"io"
)

type S3 interface {
	UploadFile(ctx context.Context, bucket, key string, data io.Reader) error
}
