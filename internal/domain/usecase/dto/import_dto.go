package dto

import (
	"errors"
	"net/url"
)

// ImportWishRequest — запрос на предварительный импорт товара по URL.
// После успешного импорта фронтенд показывает форму с заполненными полями,
// пользователь подтверждает — только тогда создаётся Item.
type ImportWishRequest struct {
	URL string `json:"url"`
}

func (r *ImportWishRequest) Validate() error {
	if r.URL == "" {
		return errors.New("url is required")
	}
	u, err := url.Parse(r.URL)
	if err != nil || u.Scheme == "" || u.Host == "" {
		return errors.New("url is invalid: must be a full URL with scheme and host")
	}
	if u.Scheme != "http" && u.Scheme != "https" {
		return errors.New("url scheme must be http or https")
	}
	return nil
}
