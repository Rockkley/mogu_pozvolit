// Package fx fetches and caches foreign exchange rates from open.er-api.com.
// It implements domain/port.RateProvider.
package fx

import (
	"context"
	"encoding/json"
	"fmt"
	"net/http"
	"sort"
	"time"

	"golang.org/x/sync/singleflight"
	"mogu_pozvolit/internal/domain/apperrors"
)

// Service loads and caches exchange rates for arbitrary base currencies.
type Service struct {
	client *http.Client
	store  *Store
	ttl    time.Duration

	// group дедуплицирует параллельные запросы к одной валюте.
	group singleflight.Group
}

func NewService(store *Store) *Service {
	return &Service{
		client: &http.Client{Timeout: 8 * time.Second},
		ttl:    12 * time.Hour,
		store:  store,
	}
}

type openERLatestResponse struct {
	Result string             `json:"result"`
	Rates  map[string]float64 `json:"rates"`
}

// GetRates возвращает курсы относительно base-валюты.
// При ошибке запроса возвращает устаревший кеш (stale fallback).
func (s *Service) GetRates(ctx context.Context, base string) (map[string]float64, time.Time, error) {
	base = normalizeCurrencyCode(base)
	if base == "" {
		return nil, time.Time{}, fmt.Errorf("%w: empty base currency", apperrors.ErrUnsupportedCurrency)
	}

	stored, hasStored, err := s.store.LoadRates(ctx, base)

	if err != nil {
		return nil, time.Time{}, err
	}

	if hasStored && time.Since(stored.updatedAt) <= s.ttl {
		return stored.rates, stored.updatedAt, nil
	}

	// Slow path: HTTP-запрос, дедуплицированный singleflight.
	//
	// ВАЖНО: передаём context.Background(), а не ctx caller'а.
	// singleflight разделяет один реальный запрос между всеми concurrent caller'ами.
	// Если ctx первого caller'а отменится (таймаут, disconnect) — HTTP-запрос прервётся,
	// и ошибку получат все остальные, у которых контексты были живыми.
	// Background-контекст изолирует сетевой запрос от жизненного цикла любого caller'а.
	type fetchResult struct {
		rates     map[string]float64
		fetchedAt time.Time
	}

	v, fetchErr, _ := s.group.Do(base, func() (any, error) {
		rates, fetchedAt, err := s.fetchRates(context.Background(), base)
		if err != nil {
			return nil, err
		}

		if err = s.store.SaveRates(context.Background(), base, rates, fetchedAt); err != nil {
			return nil, err
		}

		return fetchResult{rates: rates, fetchedAt: fetchedAt}, nil
	})

	if fetchErr != nil {
		if hasStored {
			return stored.rates, stored.updatedAt, nil
		}

		return nil, time.Time{}, fetchErr
	}

	r := v.(fetchResult)

	stored, hasStored, err = s.store.LoadRates(ctx, base)

	if err != nil {
		return nil, time.Time{}, err
	}

	if hasStored {
		return stored.rates, stored.updatedAt, nil
	}

	return r.rates, r.fetchedAt, nil
}

func (s *Service) fetchRates(ctx context.Context, base string) (map[string]float64, time.Time, error) {
	url := "https://open.er-api.com/v6/latest/" + base
	req, err := http.NewRequestWithContext(ctx, http.MethodGet, url, nil)
	if err != nil {
		return nil, time.Time{}, err
	}

	resp, err := s.client.Do(req)
	if err != nil {
		return nil, time.Time{}, err
	}
	defer resp.Body.Close()

	if resp.StatusCode < 200 || resp.StatusCode >= 300 {
		return nil, time.Time{}, fmt.Errorf("fx api status: %s", resp.Status)
	}

	var decoded openERLatestResponse
	if err := json.NewDecoder(resp.Body).Decode(&decoded); err != nil {
		return nil, time.Time{}, err
	}
	if decoded.Result != "success" {
		return nil, time.Time{}, fmt.Errorf("fx api result: %s", decoded.Result)
	}

	rates := normalizeRates(base, decoded.Rates)

	if rates == nil {
		return nil, time.Time{}, fmt.Errorf("fx api: empty rates for %s", base)
	}

	fetchedAt := time.Now().UTC()

	return rates, fetchedAt, nil
}

func (s *Service) SupportedCurrencies(ctx context.Context, base string) ([]string, error) {
	rates, _, err := s.GetRates(ctx, base)
	if err != nil {
		return nil, err
	}

	base = normalizeCurrencyCode(base)
	codes := make([]string, 0, len(rates)+1)
	codes = append(codes, base)
	for c := range rates {
		if c != base {
			codes = append(codes, c)
		}
	}
	sort.Strings(codes)

	return codes, nil
}

func normalizeRates(base string, m map[string]float64) map[string]float64 {
	if len(m) == 0 {
		return nil
	}
	out := make(map[string]float64, len(m)+1)
	base = normalizeCurrencyCode(base)
	if base != "" {
		out[base] = 1
	}

	for k, v := range m {
		code := normalizeCurrencyCode(k)
		if code == "" || v <= 0 {
			continue
		}
		out[code] = v
	}
	return out
}

// RefreshKnownRates updates rates for the requested base plus every base already
// present in the database. It is intended for the 12-hour background refresh.
func (s *Service) RefreshKnownRates(ctx context.Context, defaultBase string) error {
	bases, err := s.store.Bases(ctx)
	if err != nil {
		return err
	}

	seen := make(map[string]struct{}, len(bases)+1)
	defaultBase = normalizeCurrencyCode(defaultBase)
	if defaultBase != "" {
		seen[defaultBase] = struct{}{}
	}
	for _, base := range bases {
		base = normalizeCurrencyCode(base)
		if base != "" {
			seen[base] = struct{}{}
		}
	}

	var firstErr error
	for base := range seen {
		rates, fetchedAt, err := s.fetchRates(ctx, base)
		if err != nil {
			if firstErr == nil {
				firstErr = fmt.Errorf("refresh %s rates: %w", base, err)
			}
			continue
		}
		if err := s.store.SaveRates(ctx, base, rates, fetchedAt); err != nil && firstErr == nil {
			firstErr = fmt.Errorf("save refreshed %s rates: %w", base, err)
		}
	}
	return firstErr
}
