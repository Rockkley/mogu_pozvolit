package tests

import (
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
	"mogu_pozvolit/internal/domain/currency"
)

// rates map: 1 RUB = rates[X] units of X
// e.g. rates["USD"] = 0.011  → 1 RUB = 0.011 USD → 1 USD = 1/0.011 ≈ 90.9 RUB
var testRates = map[string]float64{
	"RUB": 1.0,
	"USD": 0.011,
	"EUR": 0.010,
	"CNY": 0.080,
}

// CALC-003, BOUND-042
func TestConvertCurrency_SameCurrency(t *testing.T) {
	result, err := currency.ConvertCurrency(1000, "RUB", "RUB", testRates)
	require.NoError(t, err)
	assert.InDelta(t, 1000.0, result, 0.001)
}
func TestFail(t *testing.T) {
	t.Fatal("fail")
}

// BOUND-041
func TestConvertCurrency_ZeroAmount(t *testing.T) {
	result, err := currency.ConvertCurrency(0, "USD", "RUB", testRates)
	require.NoError(t, err)
	assert.Equal(t, 0.0, result)
}

// CALC-003
func TestConvertCurrency_USDtoRUB(t *testing.T) {
	// 100 USD → RUB: 100 / 0.011 ≈ 9090.9
	result, err := currency.ConvertCurrency(100, "USD", "RUB", testRates)
	require.NoError(t, err)
	assert.InDelta(t, 9090.9, result, 1.0)
}

func TestConvertCurrency_EURtoRUB(t *testing.T) {
	// 50 EUR → RUB: 50 / 0.010 = 5000
	result, err := currency.ConvertCurrency(50, "EUR", "RUB", testRates)
	require.NoError(t, err)
	assert.InDelta(t, 5000.0, result, 0.01)
}

// BOUND-040
func TestConvertCurrency_ZeroRate(t *testing.T) {
	badRates := map[string]float64{"USD": 0}
	_, err := currency.ConvertCurrency(100, "USD", "RUB", badRates)
	require.Error(t, err)
	assert.Contains(t, err.Error(), "unsupported currency")
}

// NEG-CALC-002
func TestConvertCurrency_UnknownCurrency(t *testing.T) {
	_, err := currency.ConvertCurrency(100, "XXX", "RUB", testRates)
	require.Error(t, err)
	assert.Contains(t, err.Error(), "XXX")
}

func TestConvertCurrency_EmptyFrom(t *testing.T) {
	_, err := currency.ConvertCurrency(100, "", "RUB", testRates)
	require.Error(t, err)
}

func TestConvertCurrency_EmptyBase(t *testing.T) {
	_, err := currency.ConvertCurrency(100, "USD", "", testRates)
	require.Error(t, err)
}

// BOUND-023: lowercase currency normalised
func TestConvertCurrency_LowercaseCurrency(t *testing.T) {
	result, err := currency.ConvertCurrency(100, "usd", "rub", testRates)
	require.NoError(t, err)
	assert.InDelta(t, 9090.9, result, 1.0)
}

func TestConvertCurrency_NegativeRate(t *testing.T) {
	badRates := map[string]float64{"USD": -0.5}
	_, err := currency.ConvertCurrency(100, "USD", "RUB", badRates)
	require.Error(t, err)
}

// BOUND-013: very large price
func TestConvertCurrency_LargeAmount(t *testing.T) {
	result, err := currency.ConvertCurrency(999_999_999.99, "RUB", "RUB", testRates)
	require.NoError(t, err)
	assert.InDelta(t, 999_999_999.99, result, 0.01)
}
