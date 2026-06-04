package errors

import "errors"

var (
	// ErrUnsupportedMarketplace — ни один провайдер не поддерживает переданный URL.
	ErrUnsupportedMarketplace = errors.New("unsupported marketplace")

	// ErrExtractionFailed — данные есть, но распарсить не удалось.
	ErrExtractionFailed = errors.New("failed to extract product data from page")

	// ErrProductNotFound — маркетплейс вернул пустой результат.
	ErrProductNotFound = errors.New("product not found")

	// ErrAccessDenied — маркетплейс заблокировал запрос (бот-защита, капча).
	ErrAccessDenied = errors.New("marketplace blocked the request (bot protection or rate limit)")
)
