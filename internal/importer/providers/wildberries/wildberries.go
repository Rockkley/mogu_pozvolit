// internal/importer/providers/wildberries/provider.go
package wildberries

import (
	"context"
	"encoding/json"
	"fmt"
	"mogu_pozvolit/internal/importer/errors"
	"regexp"

	"mogu_pozvolit/internal/importer"
	"mogu_pozvolit/internal/importer/httpclient"
)

const source = "wildberries"

var (
	wbHostRe      = regexp.MustCompile(`(?i)(www\.)?wildberries\.ru`)
	wbProductIDRe = regexp.MustCompile(`/catalog/(\d+)/`)
)

// cardAPITemplate — полуофициальный API Wildberries для карточек товаров.
// Эндпоинт может измениться; при поломке проверить актуальный адрес.
const cardAPITemplate = "https://card.wb.ru/cards/v1/detail?appType=1&curr=rub&dest=-1257786&spp=30&nm=%s"

// Provider парсит товары Wildberries через JSON API карточек.
//
// Использование API надёжнее, чем HTML-парсинг, потому что:
//  1. API возвращает структурированные данные без JS-рендеринга
//  2. Меньше антибот-проверок, чем для обычных страниц
//  3. Стабильная схема ответа (хотя адрес эндпоинта иногда меняется)
type Provider struct {
	client *httpclient.Client
}

func New(client *httpclient.Client) *Provider {
	return &Provider{client: client}
}

func (p *Provider) Supports(url string) bool {
	return wbHostRe.MatchString(url)
}

func (p *Provider) Import(ctx context.Context, url string) (*importer.Product, error) {
	matches := wbProductIDRe.FindStringSubmatch(url)
	if len(matches) < 2 {
		return nil, fmt.Errorf("wildberries: cannot extract product ID from %q", url)
	}
	productID := matches[1]

	apiURL := fmt.Sprintf(cardAPITemplate, productID)
	body, err := p.client.GetJSON(ctx, apiURL)
	if err != nil {
		return nil, fmt.Errorf("wildberries: api call: %w", err)
	}

	product, err := parseCardResponse(body)
	if err != nil {
		return nil, fmt.Errorf("wildberries: parse: %w", err)
	}
	product.URL = url
	product.Source = source
	return product, nil
}

// ── Структуры ответа WB API ───────────────────────────────────────────────────

type cardResponse struct {
	State int `json:"state"`
	Data  struct {
		Products []wbProduct `json:"products"`
	} `json:"data"`
}

type wbProduct struct {
	ID   int    `json:"id"`
	Name string `json:"name"`

	// WB хранит цены умноженными на 100:
	// priceU = 249900 → 2499 руб. (цена без скидки)
	// salePriceU = 199900 → 1999 руб. (цена со скидкой)
	PriceU     int `json:"priceU"`
	SalePriceU int `json:"salePriceU"`

	Brand       string `json:"brand"`
	SubjectName string `json:"subjectName"` // категория
	SubjectID   int    `json:"subjectId"`
}

func parseCardResponse(body []byte) (*importer.Product, error) {
	var resp cardResponse
	if err := json.Unmarshal(body, &resp); err != nil {
		return nil, fmt.Errorf("unmarshal: %w", err)
	}
	if len(resp.Data.Products) == 0 {
		return nil, errors.ErrProductNotFound
	}

	p := resp.Data.Products[0]

	// Берём цену со скидкой, если есть.
	priceU := p.SalePriceU
	if priceU == 0 {
		priceU = p.PriceU
	}
	price := float64(priceU) / 100

	title := p.Name
	if p.Brand != "" {
		title = p.Brand + " " + p.Name
	}

	return &importer.Product{
		Title:    title,
		Price:    price,
		Currency: "RUB",
		Category: p.SubjectName,
	}, nil
}
