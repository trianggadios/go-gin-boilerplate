package media

import (
	"context"
	"io"

	"cloud.google.com/go/storage"
	"google.golang.org/api/option"
)

type GCPStorage struct {
	Client *storage.Client
	Bucket string
}

func NewGCPStorage(credential, bucket string) (StorageProvider, error) {
	client, err := storage.NewClient(
		context.Background(),
		option.WithCredentialsJSON([]byte(credential)),
	)
	if err != nil {
		return nil, err
	}
	return &GCPStorage{Client: client, Bucket: bucket}, nil
}

func (s *GCPStorage) Upload(ctx context.Context, objectName string, data []byte) (string, error) {
	wc := s.Client.Bucket(s.Bucket).Object(objectName).NewWriter(ctx)
	if _, err := wc.Write(data); err != nil {
		return "", err
	}
	if err := wc.Close(); err != nil {
		return "", err
	}
	return objectName, nil
}

// Delete implements media.StorageProvider.
func (s *GCPStorage) Delete(ctx context.Context, objectName string) error {
	if err := s.Client.Bucket(s.Bucket).Object(objectName).Delete(ctx); err != nil {
		return err
	}
	return nil
}

// Download implements media.StorageProvider.
func (s *GCPStorage) Download(ctx context.Context, objectName string) ([]byte, error) {
	rc, err := s.Client.Bucket(s.Bucket).Object(objectName).NewReader(ctx)
	if err != nil {
		return nil, err
	}
	defer rc.Close()

	data, err := io.ReadAll(rc)
	if err != nil {
		return nil, err
	}
	return data, nil
}
