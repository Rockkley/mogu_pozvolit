package dto

import (
	"errors"
	"strings"
	"unicode/utf8"

	"mogu_pozvolit/internal/domain/entity"
)

type AddItemDTO struct {
	Title       string                 `json:"title"`
	Price       float64                `json:"price"`
	Currency    string                 `json:"currency"`
	ExpenseKind entity.ExpenseKind     `json:"expense_kind,omitempty"`
	Category    entity.ExpenseCategory `json:"category,omitempty"`
	Period      entity.RecurringPeriod `json:"period,omitempty"`
	PeriodDays  int                    `json:"period_days,omitempty"`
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

	// Validate expense_kind
	switch d.ExpenseKind {
	case entity.ExpenseKindNone, entity.ExpenseKindOneTime, entity.ExpenseKindRecurring:
		// ok
	default:
		return errors.New("invalid expense_kind: must be 'one_time' or 'recurring'")
	}

	// Recurring extras
	if d.ExpenseKind == entity.ExpenseKindRecurring {
		switch d.Period {
		case entity.PeriodWeekly, entity.PeriodMonthly:
			// ok, period_days unused
		case entity.PeriodEveryNDays:
			if d.PeriodDays < 1 {
				return errors.New("period_days must be >= 1 for every_n_days period")
			}
		default:
			return errors.New("recurring expense requires a valid period: weekly|monthly|every_n_days")
		}
	}

	return nil
}
