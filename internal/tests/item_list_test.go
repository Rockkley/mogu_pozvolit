package tests

import (
	"context"
	"testing"
	"time"

	"github.com/google/uuid"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
	"mogu_pozvolit/internal/domain/apperrors"
	"mogu_pozvolit/internal/domain/entity"
	"mogu_pozvolit/internal/domain/usecase/dto"
	itemlistUC "mogu_pozvolit/internal/domain/usecase/item_list"
	"mogu_pozvolit/internal/testutil"
)

// ─── Helpers ─────────────────────────────────────────────────────────────────

func newUsecase(t *testing.T) (
	*itemlistUC.ItemListUsecase,
	*testutil.MockItemRepository,
	*testutil.MockUserRepository,
	*testutil.MockRateProvider,
	uuid.UUID,
) {
	t.Helper()
	items := testutil.NewMockItemRepository()
	users := testutil.NewMockUserRepository()
	fx := testutil.NewMockRateProvider(map[string]float64{
		"RUB": 1.0,
		"USD": 0.011, // 1 RUB = 0.011 USD  →  1 USD ≈ 90.9 RUB
		"EUR": 0.010,
	})

	userID := uuid.New()
	users.Seed(entity.User{ID: userID, Nickname: "T", Email: "t@t.ru",
		PasswordHash: "x", SalaryCurrency: "RUB"})

	uc := itemlistUC.New(items, users, fx)
	return uc, items, users, fx, userID
}

func addWishDTO(title string, price float64) dto.AddItemDTO {
	return dto.AddItemDTO{Title: title, Price: price, Currency: "RUB"}
}

// ─── WISH-001: Add wish ───────────────────────────────────────────────────────

func TestAddWish_Success(t *testing.T) {
	uc, items, _, _, userID := newUsecase(t)

	id, err := uc.AddWish(context.Background(), userID, addWishDTO("iPhone 17", 99000))
	require.NoError(t, err)
	assert.NotEqual(t, uuid.Nil, id)

	list, _ := items.ListItemsByUserAndType(context.Background(), userID, entity.Wish)
	require.Len(t, list, 1)
	assert.Equal(t, "iPhone 17", list[0].Title)
	assert.Equal(t, entity.Wish, list[0].Type)
}

// EXP-001: Add one-time expense
func TestAddExpense_OneTime(t *testing.T) {
	uc, items, _, _, userID := newUsecase(t)

	d := dto.AddItemDTO{
		Title:       "Ужин",
		Price:       2500,
		Currency:    "RUB",
		ExpenseKind: entity.ExpenseKindOneTime,
		Category:    entity.CategoryFood,
	}
	id, err := uc.AddExpense(context.Background(), userID, d)
	require.NoError(t, err)
	assert.NotEqual(t, uuid.Nil, id)

	list, _ := items.ListItemsByUserAndType(context.Background(), userID, entity.Expense)
	require.Len(t, list, 1)
	assert.Equal(t, entity.ExpenseKindOneTime, list[0].ExpenseKind)
	assert.Equal(t, entity.CategoryFood, list[0].Category)
}

// EXP-002: Recurring monthly
func TestAddExpense_RecurringMonthly(t *testing.T) {
	uc, items, _, _, userID := newUsecase(t)

	d := dto.AddItemDTO{
		Title:       "Netflix",
		Price:       799,
		Currency:    "RUB",
		ExpenseKind: entity.ExpenseKindRecurring,
		Category:    entity.CategorySubscription,
		Period:      entity.PeriodMonthly,
	}
	_, err := uc.AddExpense(context.Background(), userID, d)
	require.NoError(t, err)

	list, _ := items.ListItemsByUserAndType(context.Background(), userID, entity.Expense)
	require.Len(t, list, 1)
	assert.Equal(t, entity.PeriodMonthly, list[0].Period)
	assert.Equal(t, 0, list[0].PeriodDays)
}

// EXP-003: every_n_days
func TestAddExpense_RecurringEveryNDays(t *testing.T) {
	uc, _, _, _, userID := newUsecase(t)

	d := dto.AddItemDTO{
		Title:       "Парикмахер",
		Price:       500,
		Currency:    "RUB",
		ExpenseKind: entity.ExpenseKindRecurring,
		Period:      entity.PeriodEveryNDays,
		PeriodDays:  14,
	}
	_, err := uc.AddExpense(context.Background(), userID, d)
	require.NoError(t, err)
}

// NEG-EXP-001: Recurring without period
func TestAddExpense_Recurring_NoPeriod(t *testing.T) {
	uc, _, _, _, userID := newUsecase(t)

	d := dto.AddItemDTO{
		Title:       "X",
		Price:       100,
		Currency:    "RUB",
		ExpenseKind: entity.ExpenseKindRecurring,
		// Period intentionally omitted
	}
	_, err := uc.AddExpense(context.Background(), userID, d)
	require.Error(t, err)
	assert.Contains(t, err.Error(), "period")
}

// NEG-EXP-002: every_n_days with period_days=0
func TestAddExpense_EveryNDays_ZeroDays(t *testing.T) {
	uc, _, _, _, userID := newUsecase(t)

	d := dto.AddItemDTO{
		Title:       "X",
		Price:       100,
		Currency:    "RUB",
		ExpenseKind: entity.ExpenseKindRecurring,
		Period:      entity.PeriodEveryNDays,
		PeriodDays:  0,
	}
	_, err := uc.AddExpense(context.Background(), userID, d)
	require.Error(t, err)
}

// NEG-EXP-003: invalid expense_kind
func TestAddExpense_InvalidExpenseKind(t *testing.T) {
	uc, _, _, _, userID := newUsecase(t)

	d := dto.AddItemDTO{
		Title:       "X",
		Price:       100,
		Currency:    "RUB",
		ExpenseKind: "biweekly",
	}
	_, err := uc.AddExpense(context.Background(), userID, d)
	require.Error(t, err)
	assert.Contains(t, err.Error(), "expense_kind")
}

// BOUND-010..012
func TestAddWish_PriceValidation(t *testing.T) {
	uc, _, _, _, userID := newUsecase(t)

	cases := []struct {
		price   float64
		wantErr bool
	}{
		{0.001, false},
		{0.0, true},
		{-0.001, true},
		{999_999_999.99, false},
	}
	for _, tc := range cases {
		d := dto.AddItemDTO{Title: "T", Price: tc.price, Currency: "RUB"}
		_, err := uc.AddWish(context.Background(), userID, d)
		if tc.wantErr {
			assert.Error(t, err, "price %v should fail", tc.price)
		} else {
			assert.NoError(t, err, "price %v should succeed", tc.price)
		}
	}
}

// BOUND-014..015
func TestAddWish_TitleValidation(t *testing.T) {
	uc, _, _, _, userID := newUsecase(t)

	_, err := uc.AddWish(context.Background(), userID,
		dto.AddItemDTO{Title: "", Price: 100, Currency: "RUB"})
	require.Error(t, err)
	assert.Contains(t, err.Error(), "title")

	_, err = uc.AddWish(context.Background(), userID,
		dto.AddItemDTO{Title: "A", Price: 100, Currency: "RUB"})
	require.NoError(t, err)
}

// ─── CALC-001: Basic equivalent calculation ───────────────────────────────────

func TestCalculate_BasicEquivalent(t *testing.T) {
	uc, items, _, _, userID := newUsecase(t)

	// iPhone 99000 RUB
	items.Seed(entity.Item{
		ID: uuid.New(), UserID: userID, Title: "iPhone 17",
		Price: 99000, Currency: "RUB", CreatedAt: time.Now(), Type: entity.Wish,
	})
	// Кофе 200 RUB one_time
	items.Seed(entity.Item{
		ID: uuid.New(), UserID: userID, Title: "Кофе",
		Price: 200, Currency: "RUB", CreatedAt: time.Now(), Type: entity.Expense,
		ExpenseKind: entity.ExpenseKindOneTime,
	})

	result, err := uc.Calculate(context.Background(), userID, itemlistUC.ListQuery{
		Page: 1, PageSize: 100, BaseCurrency: "RUB",
	})
	require.NoError(t, err)
	require.Len(t, result.Wishes, 1)
	equivs := result.Wishes[0].Equivalents
	require.Len(t, equivs, 1)
	assert.Equal(t, int64(495), equivs[0].Count)
	assert.True(t, equivs[0].IsBest)
}

// CALC-002: is_best is the one with highest count
func TestCalculate_BestEquivalent(t *testing.T) {
	uc, items, _, _, userID := newUsecase(t)

	wishID := uuid.New()
	items.Seed(entity.Item{ID: wishID, UserID: userID, Title: "Goal",
		Price: 10000, Currency: "RUB", CreatedAt: time.Now(), Type: entity.Wish})

	// Expense A: 100 RUB (count=100)
	items.Seed(entity.Item{ID: uuid.New(), UserID: userID, Title: "ExpenseA",
		Price: 100, Currency: "RUB", CreatedAt: time.Now(), Type: entity.Expense,
		ExpenseKind: entity.ExpenseKindOneTime})
	// Expense B: 50 RUB (count=200) — this is best
	items.Seed(entity.Item{ID: uuid.New(), UserID: userID, Title: "ExpenseB",
		Price: 50, Currency: "RUB", CreatedAt: time.Now(), Type: entity.Expense,
		ExpenseKind: entity.ExpenseKindOneTime})
	// Expense C: 1000 RUB (count=10)
	items.Seed(entity.Item{ID: uuid.New(), UserID: userID, Title: "ExpenseC",
		Price: 1000, Currency: "RUB", CreatedAt: time.Now(), Type: entity.Expense,
		ExpenseKind: entity.ExpenseKindOneTime})

	result, err := uc.Calculate(context.Background(), userID, itemlistUC.ListQuery{
		Page: 1, PageSize: 100, BaseCurrency: "RUB",
	})
	require.NoError(t, err)
	require.Len(t, result.Wishes[0].Equivalents, 3)

	var best *itemlistUC.Equivalent
	for i := range result.Wishes[0].Equivalents {
		if result.Wishes[0].Equivalents[i].IsBest {
			e := result.Wishes[0].Equivalents[i]
			best = &e
		}
	}
	require.NotNil(t, best)
	assert.Equal(t, "ExpenseB", best.ExpenseTitle)
	assert.Equal(t, int64(200), best.Count)
}

// CALC-003: Currency conversion in calculation
func TestCalculate_CurrencyConversion(t *testing.T) {
	uc, items, _, _, userID := newUsecase(t)

	// Wish: 1000 USD → in RUB ≈ 90909 RUB (1/0.011)
	items.Seed(entity.Item{ID: uuid.New(), UserID: userID, Title: "USD Goal",
		Price: 1000, Currency: "USD", CreatedAt: time.Now(), Type: entity.Wish})
	// Expense: 1000 RUB
	items.Seed(entity.Item{ID: uuid.New(), UserID: userID, Title: "RUB Expense",
		Price: 1000, Currency: "RUB", CreatedAt: time.Now(), Type: entity.Expense,
		ExpenseKind: entity.ExpenseKindOneTime})

	result, err := uc.Calculate(context.Background(), userID, itemlistUC.ListQuery{
		Page: 1, PageSize: 100, BaseCurrency: "RUB",
	})
	require.NoError(t, err)
	require.Len(t, result.Wishes, 1)
	require.Len(t, result.Wishes[0].Equivalents, 1)

	// 1000 USD / 0.011 ≈ 90909 RUB, divided by 1000 RUB expense ≈ 91
	count := result.Wishes[0].Equivalents[0].Count
	assert.InDelta(t, int64(91), count, 1)
}

// CALC-004: Summary one_time tab
func TestCalculate_Summary_OneTime(t *testing.T) {
	uc, items, _, _, userID := newUsecase(t)
	items.Seed(entity.Item{ID: uuid.New(), UserID: userID, Title: "W",
		Price: 1, Currency: "RUB", CreatedAt: time.Now(), Type: entity.Wish})

	for _, price := range []float64{1000, 2000, 500} {
		items.Seed(entity.Item{ID: uuid.New(), UserID: userID, Title: "E",
			Price: price, Currency: "RUB", CreatedAt: time.Now(), Type: entity.Expense,
			ExpenseKind: entity.ExpenseKindOneTime})
	}

	result, err := uc.CalculateWithTab(context.Background(), userID, itemlistUC.CalculateQuery{
		ListQuery: itemlistUC.ListQuery{Page: 1, PageSize: 100, BaseCurrency: "RUB"},
		Tab:       itemlistUC.TabOneTime,
	})
	require.NoError(t, err)
	assert.InDelta(t, 3500.0, result.Summary.TotalBase, 0.01)
	assert.Equal(t, 0.0, result.Summary.TotalMonthly)
}

// CALC-005: Summary recurring tab
func TestCalculate_Summary_Recurring(t *testing.T) {
	uc, items, _, _, userID := newUsecase(t)
	items.Seed(entity.Item{ID: uuid.New(), UserID: userID, Title: "W",
		Price: 1, Currency: "RUB", CreatedAt: time.Now(), Type: entity.Wish})

	// 900 monthly → monthly_equiv = 900
	items.Seed(entity.Item{ID: uuid.New(), UserID: userID, Title: "Sub",
		Price: 900, Currency: "RUB", CreatedAt: time.Now(), Type: entity.Expense,
		ExpenseKind: entity.ExpenseKindRecurring, Period: entity.PeriodMonthly})
	// 700 weekly → monthly_equiv = 700*30/7 = 3000
	items.Seed(entity.Item{ID: uuid.New(), UserID: userID, Title: "Weekly",
		Price: 700, Currency: "RUB", CreatedAt: time.Now(), Type: entity.Expense,
		ExpenseKind: entity.ExpenseKindRecurring, Period: entity.PeriodWeekly})

	result, err := uc.CalculateWithTab(context.Background(), userID, itemlistUC.CalculateQuery{
		ListQuery: itemlistUC.ListQuery{Page: 1, PageSize: 100, BaseCurrency: "RUB"},
		Tab:       itemlistUC.TabRecurring,
	})
	require.NoError(t, err)
	assert.InDelta(t, 3900.0, result.Summary.TotalMonthly, 0.1)
	assert.InDelta(t, 910.0, result.Summary.TotalWeekly, 0.1)
}

// EXP-007: Filter by tab
func TestCalculateWithTab_Filtering(t *testing.T) {
	uc, items, _, _, userID := newUsecase(t)
	items.Seed(entity.Item{ID: uuid.New(), UserID: userID, Title: "W",
		Price: 10000, Currency: "RUB", CreatedAt: time.Now(), Type: entity.Wish})

	otID := uuid.New()
	recID := uuid.New()
	items.Seed(entity.Item{ID: otID, UserID: userID, Title: "OneTimeE",
		Price: 100, Currency: "RUB", CreatedAt: time.Now(), Type: entity.Expense,
		ExpenseKind: entity.ExpenseKindOneTime})
	items.Seed(entity.Item{ID: recID, UserID: userID, Title: "RecurringE",
		Price: 200, Currency: "RUB", CreatedAt: time.Now(), Type: entity.Expense,
		ExpenseKind: entity.ExpenseKindRecurring, Period: entity.PeriodMonthly})

	for _, tc := range []struct {
		tab        itemlistUC.ExpenseTab
		wantTitles []string
	}{
		{itemlistUC.TabOneTime, []string{"OneTimeE"}},
		{itemlistUC.TabRecurring, []string{"RecurringE"}},
		{itemlistUC.TabAll, []string{"OneTimeE", "RecurringE"}},
	} {
		t.Run(string(tc.tab), func(t *testing.T) {
			result, err := uc.CalculateWithTab(context.Background(), userID, itemlistUC.CalculateQuery{
				ListQuery: itemlistUC.ListQuery{Page: 1, PageSize: 100, BaseCurrency: "RUB"},
				Tab:       tc.tab,
			})
			require.NoError(t, err)
			require.Len(t, result.Wishes, 1)
			var titles []string
			for _, e := range result.Wishes[0].Equivalents {
				titles = append(titles, e.ExpenseTitle)
			}
			for _, want := range tc.wantTitles {
				assert.Contains(t, titles, want)
			}
			if tc.tab != itemlistUC.TabAll {
				assert.Len(t, result.Wishes[0].Equivalents, 1)
			}
		})
	}
}

// CALC-010: Empty state (no expenses)
func TestCalculate_NoExpenses(t *testing.T) {
	uc, items, _, _, userID := newUsecase(t)
	items.Seed(entity.Item{ID: uuid.New(), UserID: userID, Title: "W",
		Price: 1000, Currency: "RUB", CreatedAt: time.Now(), Type: entity.Wish})

	result, err := uc.Calculate(context.Background(), userID, itemlistUC.ListQuery{
		Page: 1, PageSize: 100, BaseCurrency: "RUB",
	})
	require.NoError(t, err)
	require.Len(t, result.Wishes, 1)
	assert.Empty(t, result.Wishes[0].Equivalents)
}

// User not found
func TestAddWish_UserNotFound(t *testing.T) {
	uc, _, _, _, _ := newUsecase(t)

	_, err := uc.AddWish(context.Background(), uuid.New(),
		dto.AddItemDTO{Title: "X", Price: 100, Currency: "RUB"})
	require.Error(t, err)
	assert.ErrorIs(t, err, apperrors.ErrUserNotFound)
}

// WISH-002: Pagination
func TestListWishes_Pagination(t *testing.T) {
	uc, items, _, _, userID := newUsecase(t)

	for i := 0; i < 20; i++ {
		items.Seed(entity.Item{ID: uuid.New(), UserID: userID,
			Title: "W", Price: 100, Currency: "RUB",
			CreatedAt: time.Now(), Type: entity.Wish})
	}

	result, err := uc.ListWishes(context.Background(), userID, itemlistUC.ListQuery{
		Page: 1, PageSize: 7, BaseCurrency: "RUB",
	})
	require.NoError(t, err)
	assert.Len(t, result.Items, 7)
	assert.Equal(t, 20, result.Total)

	result2, _ := uc.ListWishes(context.Background(), userID, itemlistUC.ListQuery{
		Page: 3, PageSize: 7, BaseCurrency: "RUB",
	})
	assert.Len(t, result2.Items, 6)

	// BOUND-035: page beyond last
	result3, _ := uc.ListWishes(context.Background(), userID, itemlistUC.ListQuery{
		Page: 9999, PageSize: 7, BaseCurrency: "RUB",
	})
	assert.Empty(t, result3.Items)
	assert.Equal(t, 20, result3.Total)
}

// NEG-CALC-002: FX error propagated
func TestCalculate_FXError(t *testing.T) {
	items := testutil.NewMockItemRepository()
	users := testutil.NewMockUserRepository()
	fx := &testutil.MockRateProvider{RatesErr: testutil.ErrInjected}

	userID := uuid.New()
	users.Seed(entity.User{ID: userID, Email: "x@x.ru", PasswordHash: "h", SalaryCurrency: "RUB"})
	items.Seed(entity.Item{ID: uuid.New(), UserID: userID, Title: "W",
		Price: 100, Currency: "RUB", CreatedAt: time.Now(), Type: entity.Wish})

	uc := itemlistUC.New(items, users, fx)
	_, err := uc.Calculate(context.Background(), userID, itemlistUC.ListQuery{
		Page: 1, PageSize: 100, BaseCurrency: "RUB",
	})
	require.Error(t, err)
}

// INT-008: calculate pagination on wishes
func TestCalculateWithTab_WishPagination(t *testing.T) {
	uc, items, _, _, userID := newUsecase(t)

	for i := 0; i < 25; i++ {
		items.Seed(entity.Item{ID: uuid.New(), UserID: userID, Title: "W",
			Price: float64(i+1) * 100, Currency: "RUB",
			CreatedAt: time.Now(), Type: entity.Wish})
	}
	items.Seed(entity.Item{ID: uuid.New(), UserID: userID, Title: "Expense",
		Price: 50, Currency: "RUB", CreatedAt: time.Now(), Type: entity.Expense,
		ExpenseKind: entity.ExpenseKindOneTime})

	result, err := uc.CalculateWithTab(context.Background(), userID, itemlistUC.CalculateQuery{
		ListQuery: itemlistUC.ListQuery{Page: 1, PageSize: 10, BaseCurrency: "RUB"},
		Tab:       itemlistUC.TabAll,
	})
	require.NoError(t, err)
	assert.Len(t, result.Wishes, 10)
	assert.Equal(t, 25, result.TotalWishes)
	assert.True(t, result.HasNext)
}
