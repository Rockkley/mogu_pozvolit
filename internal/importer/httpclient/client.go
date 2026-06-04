// internal/importer/httpclient/client.go
package httpclient

import (
	"compress/gzip"
	"context"
	"errors"
	"fmt"
	"io"
	"net/http"
	"time"
)

const (
	defaultTimeout      = 20 * time.Second
	defaultMaxBodySize  = 10 << 20 // 10 MB
	defaultMaxRedirects = 30       // увеличено для сайтов с длинными цепочками редиректов
)

// Client — HTTP клиент с браузерными заголовками для скрейпинга.
type Client struct {
	inner        *http.Client
	headers      map[string]string
	maxRedirects int
}

func New(timeout time.Duration) *Client {
	if timeout == 0 {
		timeout = defaultTimeout
	}
	c := &Client{
		maxRedirects: defaultMaxRedirects,
		headers: map[string]string{
			"User-Agent":      "Mozilla/5.0 (Windows NT 10.0; Win64; x64) AppleWebKit/537.36 (KHTML, like Gecko) Chrome/124.0.0.0 Safari/537.36",
			"Accept":          "text/html,application/xhtml+xml,application/xml;q=0.9,image/webp,*/*;q=0.8",
			"Accept-Language": "ru-RU,ru;q=0.9,en-US;q=0.8",
			"Cache-Control":   "no-cache",
			"Pragma":          "no-cache",
		},
	}
	c.inner = &http.Client{
		Timeout: timeout,
		Transport: &http.Transport{
			MaxIdleConns:       20,
			IdleConnTimeout:    30 * time.Second,
			DisableCompression: false,
		},
		CheckRedirect: func(req *http.Request, via []*http.Request) error {
			if len(via) >= c.maxRedirects {
				return errors.New("too many redirects")
			}
			return nil
		},
	}
	return c
}

// Get загружает HTML страницу. Обрабатывает gzip вручную если сервер вернул
// Content-Encoding: gzip (такое бывает когда браузер сам не добавлял заголовок).
func (c *Client) Get(ctx context.Context, url string) ([]byte, error) {
	req, err := http.NewRequestWithContext(ctx, http.MethodGet, url, nil)
	if err != nil {
		return nil, fmt.Errorf("create request: %w", err)
	}
	for k, v := range c.headers {
		req.Header.Set(k, v)
	}

	resp, err := c.inner.Do(req)
	if err != nil {
		return nil, fmt.Errorf("do request: %w", err)
	}
	defer resp.Body.Close()

	// Явно проверяем бот-блокировку до попытки читать тело.
	switch resp.StatusCode {
	case http.StatusForbidden, http.StatusTooManyRequests:
		return nil, fmt.Errorf("status %d: %w", resp.StatusCode, errAccessDenied)
	}
	if resp.StatusCode != http.StatusOK {
		return nil, fmt.Errorf("unexpected status: %d", resp.StatusCode)
	}

	reader, closeExtra, err := wrapReader(resp)
	if err != nil {
		return nil, err
	}
	if closeExtra != nil {
		defer closeExtra()
	}

	data, err := io.ReadAll(io.LimitReader(reader, defaultMaxBodySize))
	if err != nil {
		return nil, fmt.Errorf("read body: %w", err)
	}

	return data, nil
}

// GetJSON делает запрос к JSON API (без HTML заголовков).
func (c *Client) GetJSON(ctx context.Context, url string) ([]byte, error) {
	req, err := http.NewRequestWithContext(ctx, http.MethodGet, url, nil)
	if err != nil {
		return nil, fmt.Errorf("create request: %w", err)
	}
	req.Header.Set("User-Agent", c.headers["User-Agent"])
	req.Header.Set("Accept", "application/json")

	resp, err := c.inner.Do(req)
	if err != nil {
		return nil, fmt.Errorf("do request: %w", err)
	}
	defer resp.Body.Close()

	if resp.StatusCode != http.StatusOK {
		return nil, fmt.Errorf("api status: %d", resp.StatusCode)
	}

	data, err := io.ReadAll(io.LimitReader(resp.Body, defaultMaxBodySize))
	if err != nil {
		return nil, fmt.Errorf("read body: %w", err)
	}
	return data, nil
}

// errAccessDenied — пакетная переменная, чтобы не импортировать importer (цикл).
var errAccessDenied = fmt.Errorf("bot protection")

// wrapReader возвращает ридер с учётом Content-Encoding.
func wrapReader(resp *http.Response) (io.Reader, func(), error) {
	if resp.Header.Get("Content-Encoding") != "gzip" {
		return resp.Body, nil, nil
	}
	gr, err := gzip.NewReader(resp.Body)
	if err != nil {
		return nil, nil, fmt.Errorf("gzip reader: %w", err)
	}
	return gr, func() { gr.Close() }, nil
}
