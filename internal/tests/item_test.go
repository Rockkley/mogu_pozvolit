package tests

import (
	"testing"

	"github.com/stretchr/testify/assert"
	"mogu_pozvolit/internal/domain/entity"
)

// ─── EXP-002, EXP-003, EXP-006: Period and monthly equivalent calculations ──

func TestItem_DaysPerPeriod_Weekly(t *testing.T) {
	item := entity.Item{Period: entity.PeriodWeekly, ExpenseKind: entity.ExpenseKindRecurring}
	assert.Equal(t, 7, item.DaysPerPeriod())
}

func TestItem_DaysPerPeriod_Monthly(t *testing.T) {
	item := entity.Item{Period: entity.PeriodMonthly, ExpenseKind: entity.ExpenseKindRecurring}
	assert.Equal(t, 30, item.DaysPerPeriod())
}

func TestItem_DaysPerPeriod_EveryNDays(t *testing.T) {
	item := entity.Item{Period: entity.PeriodEveryNDays, PeriodDays: 14}
	assert.Equal(t, 14, item.DaysPerPeriod())
}

func TestItem_DaysPerPeriod_EveryNDays_Zero(t *testing.T) {
	item := entity.Item{Period: entity.PeriodEveryNDays, PeriodDays: 0}
	assert.Equal(t, 0, item.DaysPerPeriod())
}

func TestItem_DaysPerPeriod_None(t *testing.T) {
	item := entity.Item{Period: entity.PeriodNone}
	assert.Equal(t, 0, item.DaysPerPeriod())
}

// EXP-002
func TestItem_MonthlyEquivalent_Monthly(t *testing.T) {
	// 799 RUB monthly → MonthlyEquivalent = 799 * 30/30 = 799
	item := entity.Item{
		Price:       799,
		Period:      entity.PeriodMonthly,
		ExpenseKind: entity.ExpenseKindRecurring,
	}
	assert.InDelta(t, 799.0, item.MonthlyEquivalent(), 0.01)
}

// EXP-006
func TestItem_MonthlyEquivalent_Weekly(t *testing.T) {
	// 350 RUB weekly → 350 * 30/7 ≈ 1500
	item := entity.Item{
		Price:       350,
		Period:      entity.PeriodWeekly,
		ExpenseKind: entity.ExpenseKindRecurring,
	}
	assert.InDelta(t, 1500.0, item.MonthlyEquivalent(), 0.1)
}

// EXP-003
func TestItem_MonthlyEquivalent_EveryNDays(t *testing.T) {
	// 500 RUB every 14 days → 500 * 30/14 ≈ 1071.43
	item := entity.Item{
		Price:       500,
		Period:      entity.PeriodEveryNDays,
		PeriodDays:  14,
		ExpenseKind: entity.ExpenseKindRecurring,
	}
	assert.InDelta(t, 1071.43, item.MonthlyEquivalent(), 0.1)
}

func TestItem_MonthlyEquivalent_OneTime_ReturnsZero(t *testing.T) {
	item := entity.Item{
		Price:       5000,
		ExpenseKind: entity.ExpenseKindOneTime,
	}
	assert.Equal(t, 0.0, item.MonthlyEquivalent())
}

func TestItem_MonthlyEquivalent_NoPeriod_ReturnsZero(t *testing.T) {
	item := entity.Item{Price: 100, Period: entity.PeriodNone}
	assert.Equal(t, 0.0, item.MonthlyEquivalent())
}

// ─── ItemType constants stay as string to prevent silent corruption ──────────

func TestItemType_Constants(t *testing.T) {
	assert.Equal(t, entity.ItemType("wish"), entity.Wish)
	assert.Equal(t, entity.ItemType("expense"), entity.Expense)
}

func TestExpenseKind_Constants(t *testing.T) {
	assert.Equal(t, entity.ExpenseKind("one_time"), entity.ExpenseKindOneTime)
	assert.Equal(t, entity.ExpenseKind("recurring"), entity.ExpenseKindRecurring)
	assert.Equal(t, entity.ExpenseKind(""), entity.ExpenseKindNone)
}
