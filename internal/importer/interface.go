// internal/importer/providers/interface.go
package importer

import (
	"context"
)

type Provider interface {
	// Supports возвращает true, если провайдер умеет работать с данным URL.
	Supports(url string) bool

	// Import загружает страницу и извлекает данные о товаре.
	Import(ctx context.Context, url string) (*Product, error)
}
