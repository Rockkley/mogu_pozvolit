package importer

import (
	"context"
	"fmt"
	importer "mogu_pozvolit/internal/importer/errors"

	"mogu_pozvolit/internal/importer/providers"
)

// Service принимает URL и диспетчеризует его в нужный провайдер.
type Service struct {
	providers []providers.Provider
}

func New(pp ...providers.Provider) *Service {
	return &Service{providers: pp}
}

func (s *Service) Import(ctx context.Context, url string) (*Product, error) {
	for _, p := range s.providers {
		if p.Supports(url) {
			product, err := p.Import(ctx, url)

			if err != nil {
				return nil, fmt.Errorf("provider %T: %w", p, err)
			}

			return product, nil
		}
	}

	return nil, importer.ErrUnsupportedMarketplace
}
