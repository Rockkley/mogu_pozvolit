package port

import (
	"context"
	"time"
)

type RateProvider interface {
	GetRates(ctx context.Context, base string) (map[string]float64, time.Time, error)
	SupportedCurrencies(ctx context.Context, base string) ([]string, error)
}
