package dto

import (
	"errors"
	"strings"
	"unicode/utf8"
)

type AddItemDTO struct {
	Title    string  `json:"title"`
	Price    float64 `json:"price"`
	Currency string  `json:"currency"`
}

func (d *AddItemDTO) Validate() error {
	if utf8.RuneCountInString(d.Title) < 1 {
		return errors.New("title is required")
	}

	if strings.TrimSpace(d.Currency) == "" {
		return errors.New("currency is required")
	}

	if d.Price <= 0 {
		return errors.New("price must be positive")
	}

	d.Currency = strings.ToUpper(strings.TrimSpace(d.Currency))

	return nil
}
