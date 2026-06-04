package browser

import (
	"context"
	"fmt"
	"strings"
	"time"

	"github.com/chromedp/chromedp"

	"mogu_pozvolit/internal/importer"
	"mogu_pozvolit/internal/importer/providers/ozon"
)

// Provider реализует importer.Provider через headless-браузер для Ozon.
type Provider struct {
	browserCtx    context.Context
	allocCancel   context.CancelFunc
	browserCancel context.CancelFunc
	timeout       time.Duration
}

func New() (*Provider, context.CancelFunc, func()) {
	opts := append(chromedp.DefaultExecAllocatorOptions[:],
		chromedp.Flag("headless", true),
		chromedp.Flag("disable-gpu", true),
		chromedp.Flag("no-sandbox", true),
		chromedp.Flag("disable-dev-shm-usage", true),
		chromedp.WindowSize(1366, 768),
	)
	allocCtx, allocCancel := chromedp.NewExecAllocator(context.Background(), opts...)
	browserCtx, browserCancel := chromedp.NewContext(allocCtx)

	cleanup := func() {
		browserCancel()
		allocCancel()
	}

	return &Provider{
		browserCtx:    browserCtx,
		allocCancel:   allocCancel,
		browserCancel: browserCancel,
		timeout:       15 * time.Second,
	}, browserCancel, cleanup
}

func (p *Provider) Supports(url string) bool {
	return strings.Contains(url, "ozon.ru")
}

func (p *Provider) Import(ctx context.Context, url string) (*importer.Product, error) {
	url = ozon.CleanOzonURL(url)

	// Создаём новую вкладку из браузерного контекста
	tabCtx, tabCancel := chromedp.NewContext(p.browserCtx)
	defer tabCancel()

	timeoutCtx, cancel := context.WithTimeout(tabCtx, p.timeout)
	defer cancel()

	var htmlContent string
	err := chromedp.Run(timeoutCtx,
		chromedp.Navigate(url),
		chromedp.WaitReady("body"),
		chromedp.OuterHTML("html", &htmlContent),
	)
	if err != nil {
		return nil, fmt.Errorf("chromedp: load page: %w", err)
	}

	product, err := ozon.ExtractFromHTML(strings.NewReader(htmlContent))
	if err != nil {
		return nil, fmt.Errorf("ozon browser: extract data: %w", err)
	}

	product.URL = url
	product.Source = "ozon"

	return product, nil
}
