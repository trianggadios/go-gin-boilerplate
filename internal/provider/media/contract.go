package media

import (
	"context"
)

type StorageProvider interface {
	Upload(ctx context.Context, objectName string, data []byte) (string, error)
	Download(ctx context.Context, objectName string) ([]byte, error)
	Delete(ctx context.Context, objectName string) error
}
