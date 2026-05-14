// Package fx fetches and caches foreign exchange rates from open.er-api.com.
// It implements domain/port.RateProvider.
package fx

import (
	"context"
	"encoding/json"
	"fmt"
	"net/http"
	"sort"
	"strings"
	"sync"
	"time"

	"golang.org/x/sync/singleflight"
	"mogu_pozvolit/internal/domain/apperrors"
)

// Service loads and caches exchange rates for arbitrary base currencies.
// Rates follow the open.er-api.com v6 format:
// 1 unit of base currency = rates[target] units of target currency.
type Service struct {
	client *http.Client
	ttl    time.Duration

	mu    sync.Mutex
	cache map[string]cacheEntry // key: base currency code (uppercased)

	// group ensures that concurrent requests for the same expired base currency
	// result in exactly one outbound HTTP request (singleflight pattern).
	group singleflight.Group
}

type cacheEntry struct {
	rates     map[string]float64
	fetchedAt time.Time
}

func NewService() *Service {
	return &Service{
		client: &http.Client{Timeout: 8 * time.Second},
		ttl:    45 * time.Minute,
		cache:  make(map[string]cacheEntry),
	}
}

type openERLatestResponse struct {
	Result string             `json:"result"`
	Rates  map[string]float64 `json:"rates"`
}

// GetRates returns exchange rates with base currency as the reference unit.
// On fetch failure, returns the last cached rates (stale fallback).
func (s *Service) GetRates(ctx context.Context, base string) (map[string]float64, time.Time, error) {
	base = strings.ToUpper(strings.TrimSpace(base))

	if base == "" {
		return nil, time.Time{}, fmt.Errorf("%w: empty base currency", apperrors.ErrUnsupportedCurrency)
	}

	// Fast path: valid cache entry.
	s.mu.Lock()

	if ent, ok := s.cache[base]; ok && time.Since(ent.fetchedAt) <= s.ttl {
		rates, fetchedAt := ent.rates, ent.fetchedAt
		s.mu.Unlock()

		return rates, fetchedAt, nil
	}

	s.mu.Unlock()

	// Slow path: fetch, deduplicated across concurrent callers by singleflight.
	type fetchResult struct {
		rates     map[string]float64
		fetchedAt time.Time
	}

	v, err, _ := s.group.Do(base, func() (any, error) {
		rates, fetchedAt, err := s.fetchRates(ctx, base)

		if err != nil {
			return nil, err
		}

		return fetchResult{rates: rates, fetchedAt: fetchedAt}, nil
	})

	if err != nil {
		// On fetch failure, serve stale cache rather than returning an error.
		s.mu.Lock()
		ent, ok := s.cache[base]
		s.mu.Unlock()

		if ok {
			return ent.rates, ent.fetchedAt, nil
		}

		return nil, time.Time{}, err
	}

	r := v.(fetchResult)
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

	rates := normalizeRates(decoded.Rates)
	if rates == nil {
		return nil, time.Time{}, fmt.Errorf("fx api: empty rates for %s", base)
	}

	fetchedAt := time.Now()
	s.mu.Lock()
	s.cache[base] = cacheEntry{rates: rates, fetchedAt: fetchedAt}
	s.mu.Unlock()

	return rates, fetchedAt, nil
}

func (s *Service) SupportedCurrencies(ctx context.Context, base string) ([]string, error) {
	rates, _, err := s.GetRates(ctx, base)

	if err != nil {
		return nil, err
	}

	base = strings.ToUpper(strings.TrimSpace(base))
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

func normalizeRates(m map[string]float64) map[string]float64 {
	if len(m) == 0 {
		return nil
	}

	out := make(map[string]float64, len(m))

	for k, v := range m {
		code := strings.ToUpper(strings.TrimSpace(k))

		if code == "" || v <= 0 {
			continue
		}

		out[code] = v
	}

	return out
}
