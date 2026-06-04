package ozon

import (
	"context"
	"encoding/json"
	"fmt"
	"io"
	"mogu_pozvolit/internal/importer/errors"
	"net/url"
	"regexp"
	"strconv"
	"strings"

	"mogu_pozvolit/internal/importer"
	"mogu_pozvolit/internal/importer/httpclient"
)

const source = "ozon"

var (
	ozonHostRe  = regexp.MustCompile(`(?i)(www\.)?ozon\.ru`)
	ldJSONTagRe = regexp.MustCompile(`(?s)<script[^>]+type\s*=\s*["']application/ld\+json["'][^>]*>(.*?)</script>`)
	titleTagRe  = regexp.MustCompile(`<title[^>]*>([^<]+)</title>`)
	priceJSONRe = regexp.MustCompile(`"price"\s*:\s*["']?(\d+(?:[.,]\d+)?)["']?`)
)

// Provider парсит страницы OZON.
type Provider struct {
	client *httpclient.Client
}

func New(client *httpclient.Client) *Provider {
	return &Provider{client: client}
}

func (p *Provider) Supports(url string) bool {
	return ozonHostRe.MatchString(url)
}

func (p *Provider) Import(ctx context.Context, urlStr string) (*importer.Product, error) {
	// Убираем трекер __rr и другие ненужные параметры
	urlStr = cleanOzonURL(urlStr)

	body, err := p.client.Get(ctx, urlStr)
	if err != nil {
		if strings.Contains(err.Error(), "bot protection") {
			return nil, errors.ErrAccessDenied
		}
		return nil, fmt.Errorf("ozon: fetch page: %w", err)
	}

	product := &importer.Product{
		URL:      urlStr,
		Source:   source,
		Currency: "RUB",
	}

	// Попытка 1: schema.org LD+JSON
	if err = extractFromLDJSON(body, product); err == nil && product.Title != "" && product.Price > 0 {
		return product, nil
	}

	// Попытка 2: резервное извлечение по HTML/JSON
	extractFallback(body, product)

	if product.Title == "" {
		return nil, errors.ErrExtractionFailed
	}
	return product, nil
}

// cleanOzonURL удаляет технические параметры, вызывающие лишние редиректы.
func cleanOzonURL(rawURL string) string {
	u, err := url.Parse(rawURL)
	if err != nil {
		return rawURL
	}
	q := u.Query()
	q.Del("__rr")
	// Также можно убрать другие трекеры, если появятся
	u.RawQuery = q.Encode()
	return u.String()
}

// ── Стратегия 1: schema.org ──────────────────────────────────────────────────

type schemaProduct struct {
	Type   string      `json:"@type"`
	Name   string      `json:"name"`
	Image  interface{} `json:"image"` // string или []string
	Offers struct {
		Price         interface{} `json:"price"` // string или float64
		PriceCurrency string      `json:"priceCurrency"`
	} `json:"offers"`
}

type schemaBreadcrumb struct {
	Type            string `json:"@type"`
	ItemListElement []struct {
		Position int    `json:"position"`
		Name     string `json:"name"`
	} `json:"itemListElement"`
}

func extractFromLDJSON(body []byte, product *importer.Product) error {
	matches := ldJSONTagRe.FindAllSubmatch(body, -1)
	if len(matches) == 0 {
		return fmt.Errorf("no ld+json found")
	}

	for _, m := range matches {
		if len(m) < 2 {
			continue
		}
		content := strings.TrimSpace(string(m[1]))
		applyLDJSON([]byte(content), product)
	}
	return nil
}

func applyLDJSON(content []byte, product *importer.Product) {
	// Пробуем как массив JSON объектов
	var arr []json.RawMessage
	if json.Unmarshal(content, &arr) == nil {
		for _, item := range arr {
			parseSingleLDJSON(item, product)
		}
		return
	}
	// Пробуем как единичный объект
	parseSingleLDJSON(content, product)
}

func parseSingleLDJSON(raw json.RawMessage, product *importer.Product) {
	var typeHolder struct {
		Type string `json:"@type"`
	}
	if json.Unmarshal(raw, &typeHolder) != nil {
		return
	}

	switch typeHolder.Type {
	case "Product":
		var sp schemaProduct
		if json.Unmarshal(raw, &sp) != nil {
			return
		}
		if sp.Name != "" && product.Title == "" {
			product.Title = sp.Name
		}
		if price, ok := coercePrice(sp.Offers.Price); ok && product.Price == 0 {
			product.Price = price
		}
		if sp.Offers.PriceCurrency != "" {
			product.Currency = sp.Offers.PriceCurrency
		}
		if imgURL, ok := firstImage(sp.Image); ok && product.ImageURL == "" {
			product.ImageURL = imgURL
		}

	case "BreadcrumbList":
		var bc schemaBreadcrumb
		if json.Unmarshal(raw, &bc) != nil {
			return
		}
		// Берём последний элемент хлебных крошек, пропускаем "Главную"
		for i := len(bc.ItemListElement) - 1; i >= 0; i-- {
			name := strings.TrimSpace(bc.ItemListElement[i].Name)
			if name != "" && !isRootCrumb(name) {
				product.Category = name
				break
			}
		}
	}
}

// ── Стратегия 2: резервная ────────────────────────────────────────────────────

func extractFallback(body []byte, product *importer.Product) {
	// Заголовок страницы как источник названия
	if product.Title == "" {
		if m := titleTagRe.FindSubmatch(body); len(m) >= 2 {
			product.Title = cleanOzonTitle(string(m[1]))
		}
	}

	// Цена из любого встроенного JSON
	if product.Price == 0 {
		if m := priceJSONRe.FindSubmatch(body); len(m) >= 2 {
			if price, err := strconv.ParseFloat(
				strings.NewReplacer(",", ".").Replace(string(m[1])),
				64,
			); err == nil && price > 0 {
				product.Price = price
			}
		}
	}
}

// ── Вспомогательные функции ───────────────────────────────────────────────────

func coercePrice(v interface{}) (float64, bool) {
	switch val := v.(type) {
	case float64:
		return val, val > 0
	case string:
		clean := strings.NewReplacer(" ", "", ",", ".", "\u00a0", "").Replace(val)
		f, err := strconv.ParseFloat(clean, 64)
		return f, err == nil && f > 0
	}
	return 0, false
}

func firstImage(v interface{}) (string, bool) {
	switch val := v.(type) {
	case string:
		return val, val != ""
	case []interface{}:
		if len(val) > 0 {
			if s, ok := val[0].(string); ok {
				return s, true
			}
		}
	}
	return "", false
}

// cleanOzonTitle убирает суффиксы типа "| OZON" или "— купить в интернет-магазине".
func cleanOzonTitle(s string) string {
	cutoffs := []string{" — купить", " | OZON", " | Ozon", " - OZON", " - купить"}
	for _, cut := range cutoffs {
		if idx := strings.Index(s, cut); idx > 0 {
			s = s[:idx]
		}
	}
	return strings.TrimSpace(s)
}

func isRootCrumb(name string) bool {
	lower := strings.ToLower(name)
	return lower == "главная" || lower == "ozon" || lower == "main" || lower == "каталог"
}

// ExtractFromHTML парсит HTML и возвращает Product. Публичная функция для
// использования браузерными провайдерами.
func ExtractFromHTML(r io.Reader) (*importer.Product, error) {
	body, err := io.ReadAll(r)
	if err != nil {
		return nil, err
	}
	product := &importer.Product{Currency: "RUB"}
	if err = extractFromLDJSON(body, product); err == nil && product.Title != "" && product.Price > 0 {
		return product, nil
	}
	extractFallback(body, product)
	if product.Title == "" {
		return nil, errors.ErrExtractionFailed
	}
	return product, nil
}

// CleanOzonURL удаляет нежелательные query-параметры.
func CleanOzonURL(rawURL string) string {
	u, err := url.Parse(rawURL)
	if err != nil {
		return rawURL
	}
	q := u.Query()
	q.Del("__rr")
	u.RawQuery = q.Encode()
	return u.String()
}
