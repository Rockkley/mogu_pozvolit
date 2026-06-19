package dto

import (
	"errors"
	"mogu_pozvolit/internal/domain/apperrors"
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
	Source      entity.ItemSource      `json:"source,omitempty"`
}

func (d *AddItemDTO) Validate() error {
	if utf8.RuneCountInString(d.Title) < 1 {
		return apperrors.NewValidation("title is required")
	}

	if strings.TrimSpace(d.Currency) == "" {
		return apperrors.NewValidation("currency is required")
	}

	if d.Price <= 0 {
		return apperrors.NewValidation("price must be positive")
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
				return apperrors.NewValidation("period_days must be >= 1 for every_n_days period")
			}
		default:
			return apperrors.NewValidation("recurring expense requires a valid period: weekly|monthly|every_n_days")
		}
	}

	// Validate source
	switch d.Source {
	case entity.SourceManual, entity.SourceAudit, entity.SourceImport, "":
		// ok
	default:
		return apperrors.NewValidation("invalid source: must be 'manual', 'audit', or 'import'")
	}

	return nil
}
