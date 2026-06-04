// internal/importer/providers/interface.go
package providers

import (
	"context"

	"mogu_pozvolit/internal/importer"
)

type Provider interface {
	// Supports возвращает true, если провайдер умеет работать с данным URL.
	Supports(url string) bool

	// Import загружает страницу и извлекает данные о товаре.
	Import(ctx context.Context, url string) (*importer.Product, error)
}
