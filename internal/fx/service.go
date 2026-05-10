package fx

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"net/http"
	"sort"
	"strings"
	"sync"
	"time"
)

// Service loads and caches exchange rates for arbitrary base currencies.
// Rates are expected to follow the open.er-api.com v6 format:
// - 1 unit of base currency equals rates[target] units of target currency.
type Service struct {
	client *http.Client
	ttl    time.Duration

	mu    sync.Mutex
	cache map[string]cacheEntry // key: base currency code (uppercased)
}

type cacheEntry struct {
	rates     map[string]float64 // key: target currency code (uppercased)
	fetchedAt time.Time
}

// NewService creates a rates service with an in-memory TTL cache.
func NewService() *Service {
	return &Service{
		client: &http.Client{Timeout: 8 * time.Second},
		ttl:    45 * time.Minute,
		cache:  make(map[string]cacheEntry),
	}
}

var ErrUnsupportedCurrency = errors.New("unsupported currency code")

type openERLatestResponse struct {
	Result            string             `json:"result"`
	BaseCode          string             `json:"base_code"`
	TimeLastUpdateUTC string             `json:"time_last_update_utc"`
	Rates             map[string]float64 `json:"rates"`
}

func (s *Service) GetRates(ctx context.Context, base string) (map[string]float64, time.Time, error) {
	base = strings.ToUpper(strings.TrimSpace(base))
	if base == "" {
		return nil, time.Time{}, fmt.Errorf("%w: empty base currency", ErrUnsupportedCurrency)
	}

	s.mu.Lock()
	if ent, ok := s.cache[base]; ok {
		// TTL hit: return immediately.
		if time.Since(ent.fetchedAt) <= s.ttl {
			rates := ent.rates
			s.mu.Unlock()
			return rates, ent.fetchedAt, nil
		}
	}
	s.mu.Unlock()

	// TTL miss (or no entry): refresh.
	url := "https://open.er-api.com/v6/latest/" + base
	req, err := http.NewRequestWithContext(ctx, http.MethodGet, url, nil)
	if err != nil {
		return nil, time.Time{}, err
	}

	resp, err := s.client.Do(req)
	if err != nil {
		return s.getRatesFromCacheOrErr(base, err)
	}
	defer resp.Body.Close()

	if resp.StatusCode < 200 || resp.StatusCode >= 300 {
		return s.getRatesFromCacheOrErr(base, fmt.Errorf("fx api status: %s", resp.Status))
	}

	var decoded openERLatestResponse
	if err := json.NewDecoder(resp.Body).Decode(&decoded); err != nil {
		return s.getRatesFromCacheOrErr(base, err)
	}
	if decoded.Result != "success" {
		return s.getRatesFromCacheOrErr(base, fmt.Errorf("fx api result: %s", decoded.Result))
	}

	// open.er-api returns rates for target currency codes relative to 1 unit of base.
	rates := normalizeRates(decoded.Rates)
	if rates == nil {
		return s.getRatesFromCacheOrErr(base, fmt.Errorf("fx api missing rates"))
	}

	fetchedAt := time.Now()
	s.mu.Lock()
	s.cache[base] = cacheEntry{rates: rates, fetchedAt: fetchedAt}
	s.mu.Unlock()
	return rates, fetchedAt, nil
}

func (s *Service) getRatesFromCacheOrErr(base string, originalErr error) (map[string]float64, time.Time, error) {
	s.mu.Lock()
	ent, ok := s.cache[base]
	s.mu.Unlock()
	if ok {
		// Fallback to last successful answer if API is temporarily unavailable.
		return ent.rates, ent.fetchedAt, nil
	}
	return nil, time.Time{}, originalErr
}

func normalizeRates(m map[string]float64) map[string]float64 {
	if len(m) == 0 {
		return nil
	}
	out := make(map[string]float64, len(m)+1)
	for k, v := range m {
		code := strings.ToUpper(strings.TrimSpace(k))
		if code == "" {
			continue
		}
		// Drop non-positive rates defensively.
		if v <= 0 {
			continue
		}
		out[code] = v
	}
	return out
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
		if c == base {
			continue
		}
		codes = append(codes, c)
	}
	sort.Strings(codes)
	return codes, nil
}

// ConvertToBase converts amount FROM `from` currency INTO `base` currency,
// using rates of the form: 1 base = rates[target] * target.
func ConvertToBase(amount float64, from, base string, rates map[string]float64) (float64, error) {
	from = strings.ToUpper(strings.TrimSpace(from))
	base = strings.ToUpper(strings.TrimSpace(base))

	if amount == 0 {
		return 0, nil
	}
	if from == base {
		return amount, nil
	}
	if from == "" || base == "" {
		return 0, fmt.Errorf("%w: empty currency", ErrUnsupportedCurrency)
	}
	r, ok := rates[from]
	if !ok || r <= 0 {
		return 0, fmt.Errorf("%w: %s", ErrUnsupportedCurrency, from)
	}
	// 1 base = r * from => 1 from = 1/r * base.
	return amount / r, nil
}
