package setup

import (
	"fmt"

	"github.com/trianggadios/go-gin-boilerplate/internal/provider/media"
)

type Provider struct {
	Storage media.StorageProvider
}

type ProviderOptions func(*Provider) error

func WithStorageProvider(bucket string, credential string) ProviderOptions {
	return func(p *Provider) error {
		client, err := media.NewGCPStorage(credential, bucket)
		if err != nil {
			return fmt.Errorf("failed to init GCP storage: %w", err)
		}
		p.Storage = client
		return nil
	}
}

func NewProvider(opts ...ProviderOptions) (*Provider, error) {
	p := &Provider{}
	for _, opt := range opts {
		if err := opt(p); err != nil {
			return nil, err
		}
	}
	return p, nil
}
