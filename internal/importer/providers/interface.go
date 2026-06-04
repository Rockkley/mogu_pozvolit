package providers

import (
	"context"

	"mogu_pozvolit/internal/importer"
)

type Provider interface {
	Supports(url string) bool
	Import(ctx context.Context, url string) (*importer.Product, error)
}
