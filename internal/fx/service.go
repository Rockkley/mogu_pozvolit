// Package fx fetches and caches foreign exchange rates from open.er-api.com.
// It implements domain/port.RateProvider.
package fx

import (
	"context"
	"encoding/json"
	"fmt"
	"mogu_pozvolit/internal/importer"
	"mogu_pozvolit/internal/importer/httpclient"
	"mogu_pozvolit/internal/importer/providers/ozon"
	"mogu_pozvolit/internal/importer/providers/wildberries"
	"net/http"
	"sort"
	"strings"
	"sync"
	"time"

	"golang.org/x/sync/singleflight"
	"mogu_pozvolit/internal/domain/apperrors"
)

var ImporterModule = fx.Module("importer",
	fx.Provide(
		// HTTP клиент с таймаутом 20 секунд — достаточно для медленных маркетплейсов
		func() *httpclient.Client {
			return httpclient.New(20 * time.Second)
		},

		// Провайдеры маркетплейсов
		func(c *httpclient.Client) *ozon.Provider { return ozon.New(c) },
		func(c *httpclient.Client) *wildberries.Provider { return wildberries.New(c) },

		// Сервис импорта — собирает все провайдеры
		func(
			o *ozon.Provider,
			wb *wildberries.Provider,
		) *importer.Service {
			return importer.New(o, wb)
		},
	),
)

// Service loads and caches exchange rates for arbitrary base currencies.
type Service struct {
	client *http.Client
	ttl    time.Duration

	mu    sync.Mutex
	cache map[string]cacheEntry

	// group дедуплицирует параллельные запросы к одной валюте.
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

// GetRates возвращает курсы относительно base-валюты.
// При ошибке запроса возвращает устаревший кеш (stale fallback).
func (s *Service) GetRates(ctx context.Context, base string) (map[string]float64, time.Time, error) {
	base = strings.ToUpper(strings.TrimSpace(base))
	if base == "" {
		return nil, time.Time{}, fmt.Errorf("%w: empty base currency", apperrors.ErrUnsupportedCurrency)
	}

	// Fast path: актуальный кеш.
	s.mu.Lock()
	if ent, ok := s.cache[base]; ok && time.Since(ent.fetchedAt) <= s.ttl {
		rates, fetchedAt := ent.rates, ent.fetchedAt
		s.mu.Unlock()
		return rates, fetchedAt, nil
	}
	s.mu.Unlock()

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

	v, err, _ := s.group.Do(base, func() (any, error) {
		rates, fetchedAt, err := s.fetchRates(context.Background(), base)
		if err != nil {
			return nil, err
		}
		return fetchResult{rates: rates, fetchedAt: fetchedAt}, nil
	})

	if err != nil {
		// Stale fallback: лучше вернуть устаревшие данные, чем отдать ошибку.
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
