package item_list

import (
	"context"
	"errors"
	"fmt"
	"math"
	"sort"
	"time"

	"github.com/google/uuid"
	"mogu_pozvolit/internal/domain/apperrors"
	"mogu_pozvolit/internal/domain/currency"
	"mogu_pozvolit/internal/domain/entity"
	"mogu_pozvolit/internal/domain/port"
	"mogu_pozvolit/internal/domain/usecase/dto"
	"mogu_pozvolit/internal/repository"
)

type ItemListUsecase struct {
	items repository.ItemRepositoryInterface
	users repository.UserRepositoryInterface
	fx    port.RateProvider
}

func New(items repository.ItemRepositoryInterface, users repository.UserRepositoryInterface, fxSvc port.RateProvider) *ItemListUsecase {
	return &ItemListUsecase{items: items, users: users, fx: fxSvc}
}

// ── Add ──────────────────────────────────────────────────────────────────────

func (u *ItemListUsecase) AddWish(ctx context.Context, userID uuid.UUID, d dto.AddItemDTO) (uuid.UUID, error) {
	return u.addItem(ctx, userID, d, entity.Wish)
}

func (u *ItemListUsecase) AddExpense(ctx context.Context, userID uuid.UUID, d dto.AddItemDTO) (uuid.UUID, error) {
	return u.addItem(ctx, userID, d, entity.Expense)
}

func (u *ItemListUsecase) addItem(ctx context.Context, userID uuid.UUID, d dto.AddItemDTO, typ entity.ItemType) (uuid.UUID, error) {
	if err := d.Validate(); err != nil {
		return uuid.Nil, err
	}

	if err := u.requireUser(ctx, userID); err != nil {
		return uuid.Nil, err
	}

	id := uuid.New()

	item := entity.Item{
		ID:          id,
		UserID:      userID,
		Title:       d.Title,
		Price:       d.Price,
		Currency:    d.Currency,
		CreatedAt:   time.Now().UTC(),
		Type:        typ,
		ExpenseKind: d.ExpenseKind,
		Category:    d.Category,
		Period:      d.Period,
		PeriodDays:  d.PeriodDays,
		Source:      d.Source,
	}

	if err := u.items.AddItem(ctx, item); err != nil {
		return uuid.Nil, fmt.Errorf("add item: %w", err)
	}

	return id, nil
}

// ── Delete ───────────────────────────────────────────────────────────────────

func (u *ItemListUsecase) DeleteWish(ctx context.Context, userID uuid.UUID, itemID uuid.UUID) error {
	return u.deleteItem(ctx, userID, itemID)
}

func (u *ItemListUsecase) DeleteExpense(ctx context.Context, userID uuid.UUID, itemID uuid.UUID) error {
	return u.deleteItem(ctx, userID, itemID)
}

func (u *ItemListUsecase) deleteItem(ctx context.Context, userID uuid.UUID, itemID uuid.UUID) error {
	if err := u.items.DeleteItem(ctx, userID, itemID); err != nil {
		if errors.Is(err, apperrors.ErrItemNotFound) {
			return apperrors.ErrItemNotFound
		}
		return fmt.Errorf("delete item: %w", err)
	}
	return nil
}

// ── List ─────────────────────────────────────────────────────────────────────

type SortKey string

const (
	SortName SortKey = "name"
	SortCost SortKey = "cost"
	SortDate SortKey = "date"
)

type ListQuery struct {
	Page         int
	PageSize     int
	Sort         SortKey
	Dir          string // "asc" | "desc"
	BaseCurrency string
}

type ItemResult struct {
	Item      entity.Item
	PriceBase float64
}

type ListResult struct {
	Items []ItemResult
	Total int
}

func (u *ItemListUsecase) ListWishes(ctx context.Context, userID uuid.UUID, q ListQuery) (ListResult, error) {
	return u.list(ctx, userID, entity.Wish, q)
}

func (u *ItemListUsecase) ListExpenses(ctx context.Context, userID uuid.UUID, q ListQuery) (ListResult, error) {
	return u.list(ctx, userID, entity.Expense, q)
}

func (u *ItemListUsecase) list(ctx context.Context, userID uuid.UUID, typ entity.ItemType, q ListQuery) (ListResult, error) {
	if err := u.requireUser(ctx, userID); err != nil {
		return ListResult{}, err
	}

	q = normalizeQuery(q)

	items, err := u.items.ListItemsByUserAndType(ctx, userID, typ)
	if err != nil {
		return ListResult{}, err
	}

	rates, _, err := u.fx.GetRates(ctx, q.BaseCurrency)
	if err != nil {
		return ListResult{}, err
	}

	type pair struct {
		item      entity.Item
		priceBase float64
	}

	pairs := make([]pair, len(items))
	for i, item := range items {
		pb, err := currency.ConvertCurrency(item.Price, item.Currency, q.BaseCurrency, rates)
		if err != nil {
			return ListResult{}, err
		}
		pairs[i] = pair{item: item, priceBase: pb}
	}

	sort.SliceStable(pairs, func(i, j int) bool {
		a, b := pairs[i], pairs[j]
		return itemLess(
			a.item.Title, b.item.Title,
			a.priceBase, b.priceBase,
			a.item.CreatedAt, b.item.CreatedAt,
			q.Sort, q.Dir,
		)
	})

	total := len(pairs)
	start := (q.Page - 1) * q.PageSize
	if start >= total {
		return ListResult{Items: []ItemResult{}, Total: total}, nil
	}
	end := start + q.PageSize
	if end > total {
		end = total
	}

	results := make([]ItemResult, end-start)
	for i, p := range pairs[start:end] {
		results[i] = ItemResult{Item: p.item, PriceBase: p.priceBase}
	}

	return ListResult{Items: results, Total: total}, nil
}

// ── Calculate ────────────────────────────────────────────────────────────────

// ExpenseTab controls which expenses are included in the Calculate result.
type ExpenseTab string

const (
	TabAll       ExpenseTab = "all"
	TabOneTime   ExpenseTab = "one_time"
	TabRecurring ExpenseTab = "recurring"
)

type Equivalent struct {
	ExpenseTitle     string  `json:"expense_title"`
	ExpensePrice     float64 `json:"expense_price"`
	ExpenseCurrency  string  `json:"expense_currency"`
	ExpensePriceBase float64 `json:"expense_price_base"`
	ExpenseCreatedAt int64   `json:"expense_created_at"`
	ExpenseKind      string  `json:"expense_kind"`
	Category         string  `json:"category"`
	Period           string  `json:"period"`
	PeriodDays       int     `json:"period_days,omitempty"`
	Count            int64   `json:"count"`
	IsBest           bool    `json:"is_best"`
}

type WishEquivalent struct {
	WishTitle     string       `json:"wish_title"`
	WishPrice     float64      `json:"wish_price"`
	WishCurrency  string       `json:"wish_currency"`
	WishPriceBase float64      `json:"wish_price_base"`
	WishCreatedAt int64        `json:"wish_created_at"`
	Equivalents   []Equivalent `json:"equivalents"`
}

// ExpenseSummary is the aggregated totals shown at the bottom of each tab.
type ExpenseSummary struct {
	// TotalBase is the sum of all expense prices in base currency.
	// For one_time: simple sum.
	// For recurring: sum of monthly equivalents (normalised to 30-day month).
	TotalBase    float64 `json:"total_base"`
	TotalMonthly float64 `json:"total_monthly"` // recurring: sum of monthly-normalised prices
	TotalWeekly  float64 `json:"total_weekly"`  // recurring: total_monthly / 30 * 7
	BaseCurrency string  `json:"base_currency"`
}

type CalculateResult struct {
	BaseCurrency   string           `json:"base_currency"`
	RatesUpdatedAt int64            `json:"rates_updated_at"`
	Tab            string           `json:"tab"`
	Wishes         []WishEquivalent `json:"wishes"`
	Page           int              `json:"page"`
	PageSize       int              `json:"page_size"`
	TotalWishes    int              `json:"total_wishes"`
	HasNext        bool             `json:"has_next"`
	Summary        ExpenseSummary   `json:"summary"`
}

// CalculateQuery extends ListQuery with the expense tab filter.
type CalculateQuery struct {
	ListQuery
	Tab ExpenseTab
}

func (u *ItemListUsecase) Calculate(ctx context.Context, userID uuid.UUID, q ListQuery) (*CalculateResult, error) {
	return u.CalculateWithTab(ctx, userID, CalculateQuery{ListQuery: q, Tab: TabAll})
}

func (u *ItemListUsecase) CalculateWithTab(ctx context.Context, userID uuid.UUID, q CalculateQuery) (*CalculateResult, error) {
	if err := u.requireUser(ctx, userID); err != nil {
		return nil, err
	}

	q.ListQuery = normalizeQuery(q.ListQuery)
	if q.Tab == "" {
		q.Tab = TabAll
	}

	rates, ratesUpdatedAt, err := u.fx.GetRates(ctx, q.BaseCurrency)
	if err != nil {
		return nil, err
	}

	wishes, err := u.items.ListItemsByUserAndType(ctx, userID, entity.Wish)
	if err != nil {
		return nil, err
	}

	allExpenses, err := u.items.ListItemsByUserAndType(ctx, userID, entity.Expense)
	if err != nil {
		return nil, err
	}

	// Filter expenses by tab
	expenses := filterExpensesByTab(allExpenses, q.Tab)

	// Build summary from the *filtered* expense set
	summary, err := buildSummary(expenses, q.BaseCurrency, rates)
	if err != nil {
		return nil, err
	}
	summary.BaseCurrency = q.BaseCurrency

	rows, err := u.buildWishRows(wishes, expenses, q.BaseCurrency, rates)
	if err != nil {
		return nil, err
	}

	sortWishRows(rows, q.Sort, q.Dir)

	totalWishes := len(rows)
	start := (q.Page - 1) * q.PageSize
	if start > totalWishes {
		start = totalWishes
	}
	end := start + q.PageSize
	if end > totalWishes {
		end = totalWishes
	}

	out := &CalculateResult{
		BaseCurrency:   q.BaseCurrency,
		RatesUpdatedAt: ratesUpdatedAt.Unix(),
		Tab:            string(q.Tab),
		Wishes:         make([]WishEquivalent, 0, end-start),
		Page:           q.Page,
		PageSize:       q.PageSize,
		TotalWishes:    totalWishes,
		HasNext:        q.Page*q.PageSize < totalWishes,
		Summary:        summary,
	}

	for _, row := range rows[start:end] {
		out.Wishes = append(out.Wishes, buildWishEquivalent(row, q.Sort, q.Dir))
	}

	return out, nil
}

// filterExpensesByTab returns the subset of expenses for the given tab.
func filterExpensesByTab(expenses []entity.Item, tab ExpenseTab) []entity.Item {
	if tab == TabAll {
		return expenses
	}
	out := expenses[:0:0]
	for _, e := range expenses {
		if tab == TabOneTime && e.ExpenseKind == entity.ExpenseKindOneTime {
			out = append(out, e)
		} else if tab == TabRecurring && e.ExpenseKind == entity.ExpenseKindRecurring {
			out = append(out, e)
		}
	}
	return out
}

// buildSummary calculates totals for the given expense set in base currency.
func buildSummary(expenses []entity.Item, base string, rates map[string]float64) (ExpenseSummary, error) {
	var totalOneTime, totalMonthly float64

	for _, e := range expenses {
		pb, err := currency.ConvertCurrency(e.Price, e.Currency, base, rates)
		if err != nil {
			return ExpenseSummary{}, err
		}

		switch e.ExpenseKind {
		case entity.ExpenseKindOneTime:
			totalOneTime += pb
		case entity.ExpenseKindRecurring:
			days := e.DaysPerPeriod()
			if days > 0 {
				totalMonthly += pb * 30.0 / float64(days)
			}
		default:
			// Legacy items with empty kind — count as one-time
			totalOneTime += pb
		}
	}

	return ExpenseSummary{
		TotalBase:    totalOneTime + totalMonthly,
		TotalMonthly: totalMonthly,
		TotalWeekly:  totalMonthly / 30.0 * 7.0,
	}, nil
}

// ── Calculate helpers ─────────────────────────────────────────────────────────

type calcEquiv struct {
	expense   entity.Item
	priceBase float64
	count     int64
}

type calcWish struct {
	wish      entity.Item
	priceBase float64
	equivs    []calcEquiv
}

func (u *ItemListUsecase) buildWishRows(
	wishes, expenses []entity.Item,
	base string,
	rates map[string]float64,
) ([]calcWish, error) {
	rows := make([]calcWish, 0, len(wishes))

	for _, w := range wishes {
		wb, err := currency.ConvertCurrency(w.Price, w.Currency, base, rates)
		if err != nil {
			return nil, err
		}

		equivs, err := buildEquivs(wb, expenses, base, rates)
		if err != nil {
			return nil, err
		}

		rows = append(rows, calcWish{wish: w, priceBase: wb, equivs: equivs})
	}

	return rows, nil
}

func buildEquivs(
	wishPriceBase float64,
	expenses []entity.Item,
	base string,
	rates map[string]float64,
) ([]calcEquiv, error) {
	equivs := make([]calcEquiv, 0, len(expenses))

	for _, e := range expenses {
		if e.Price <= 0 {
			continue
		}

		eb, err := currency.ConvertCurrency(e.Price, e.Currency, base, rates)
		if err != nil {
			return nil, err
		}

		if eb <= 0 {
			continue
		}

		equivs = append(equivs, calcEquiv{
			expense:   e,
			priceBase: eb,
			count:     int64(math.Round(wishPriceBase / eb)),
		})
	}

	return equivs, nil
}

func sortWishRows(rows []calcWish, key SortKey, dir string) {
	sort.SliceStable(rows, func(i, j int) bool {
		a, b := rows[i], rows[j]
		return itemLess(
			a.wish.Title, b.wish.Title,
			a.priceBase, b.priceBase,
			a.wish.CreatedAt, b.wish.CreatedAt,
			key, dir,
		)
	})
}

func buildWishEquivalent(row calcWish, key SortKey, dir string) WishEquivalent {
	positive := make([]calcEquiv, 0, len(row.equivs))
	var maxCnt int64 = -1

	for _, e := range row.equivs {
		if e.count <= 0 {
			continue
		}
		positive = append(positive, e)
		if e.count > maxCnt {
			maxCnt = e.count
		}
	}

	sort.SliceStable(positive, func(i, j int) bool {
		a, b := positive[i], positive[j]
		return itemLess(
			a.expense.Title, b.expense.Title,
			a.priceBase, b.priceBase,
			a.expense.CreatedAt, b.expense.CreatedAt,
			key, dir,
		)
	})

	equivOut := make([]Equivalent, 0, len(positive))
	bestMarked := false
	for _, e := range positive {
		isBest := !bestMarked && maxCnt >= 0 && e.count == maxCnt
		if isBest {
			bestMarked = true
		}
		equivOut = append(equivOut, Equivalent{
			ExpenseTitle:     e.expense.Title,
			ExpensePrice:     e.expense.Price,
			ExpenseCurrency:  e.expense.Currency,
			ExpensePriceBase: e.priceBase,
			ExpenseCreatedAt: e.expense.CreatedAt.Unix(),
			ExpenseKind:      string(e.expense.ExpenseKind),
			Category:         string(e.expense.Category),
			Period:           string(e.expense.Period),
			PeriodDays:       e.expense.PeriodDays,
			Count:            e.count,
			IsBest:           isBest,
		})
	}

	return WishEquivalent{
		WishTitle:     row.wish.Title,
		WishPrice:     row.wish.Price,
		WishCurrency:  row.wish.Currency,
		WishPriceBase: row.priceBase,
		WishCreatedAt: row.wish.CreatedAt.Unix(),
		Equivalents:   equivOut,
	}
}

// ── Currencies ───────────────────────────────────────────────────────────────

func (u *ItemListUsecase) SupportedCurrencies(ctx context.Context, base string) ([]string, error) {
	if base == "" {
		base = "RUB"
	}
	return u.fx.SupportedCurrencies(ctx, base)
}

// GetExchangeRates returns the fx rates map for the given base currency.
// Map form: 1 base = rates[target] units of target (e.g. base=RUB → rates["USD"]=0.011).
// This is the same map used internally by Calculate and List, exposed for the
// frontend so it can convert user-entered amounts without a round-trip through the DB.
func (u *ItemListUsecase) GetExchangeRates(ctx context.Context, base string) (map[string]float64, error) {
	if base == "" {
		base = "RUB"
	}
	rates, _, err := u.fx.GetRates(ctx, base)
	return rates, err
}

// ── Shared helpers ────────────────────────────────────────────────────────────

func (u *ItemListUsecase) requireUser(ctx context.Context, id uuid.UUID) error {
	ok, err := u.users.UserExists(ctx, id)
	if err != nil {
		return err
	}
	if !ok {
		return apperrors.ErrUserNotFound
	}
	return nil
}

func normalizeQuery(q ListQuery) ListQuery {
	if q.Page < 1 {
		q.Page = 1
	}
	if q.PageSize < 1 {
		q.PageSize = 5
	}
	if q.Sort == "" {
		q.Sort = SortName
	}
	if q.Dir != "desc" {
		q.Dir = "asc"
	}
	if q.BaseCurrency == "" {
		q.BaseCurrency = "RUB"
	}
	return q
}

func itemLess(
	aTitle, bTitle string,
	aPrice, bPrice float64,
	aDate, bDate time.Time,
	key SortKey,
	dir string,
) bool {
	asc := dir != "desc"

	switch key {
	case SortCost:
		if aPrice != bPrice {
			return (aPrice < bPrice) == asc
		}
	case SortDate:
		if !aDate.Equal(bDate) {
			return aDate.Before(bDate) == asc
		}
	default:
		if aTitle != bTitle {
			return (aTitle < bTitle) == asc
		}
	}

	return aDate.Before(bDate)
}
