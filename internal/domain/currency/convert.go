// Package currency provides pure domain helpers for currency conversion.
// It depends only on apperrors — no infrastructure packages.
package currency

import (
	"fmt"
	"strings"

	"mogu_pozvolit/internal/domain/apperrors"
)

// ConvertToBase converts amount from currency `from` into currency `base`,
// using a rates map of the form: 1 base = rates[target] units of target.
//
// Example: base=RUB, rates["USD"]=0.011 → 1 RUB = 0.011 USD
//
//	ConvertToBase(100, "USD", "RUB", rates) → 100 / 0.011 ≈ 9090 RUB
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
		return 0, fmt.Errorf("%w: empty currency", apperrors.ErrUnsupportedCurrency)
	}
	r, ok := rates[from]
	if !ok || r <= 0 {
		return 0, fmt.Errorf("%w: %s", apperrors.ErrUnsupportedCurrency, from)
	}
	// 1 base = r * from  →  1 from = (1/r) * base
	return amount / r, nil
}
