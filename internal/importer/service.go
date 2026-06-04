package importer

import (
	"context"
	"errors"

	"mogu_pozvolit/internal/importer/providers"
)

var ErrUnsupportedMarketplace = errors.New("unsupported marketplace")

type Service struct {
	providers []providers.Provider
}

func New(providers ...providers.Provider) *Service {
	return &Service{providers: providers}
}

func (s *Service) Import(ctx context.Context, url string) (*Product, error) {
	for _, provider := range s.providers {
		if provider.Supports(url) {
			return provider.Import(ctx, url)
		}
	}

	return nil, ErrUnsupportedMarketplace
}
