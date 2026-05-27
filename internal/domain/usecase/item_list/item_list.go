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
		ID:        id,
		UserID:    userID,
		Title:     d.Title,
		Price:     d.Price,
		Currency:  d.Currency,
		CreatedAt: time.Now().UTC(),
		Type:      typ,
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

// deleteItem does NOT call requireUser: the DELETE query already filters by
// user_id, so a missing item and a wrong owner both surface as ErrItemNotFound.
// An extra SELECT for user existence would be a redundant round-trip.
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

// ItemResult pairs an item with its price converted to the requested base currency.
// Enrichment is done in the usecase — transport layer only maps to JSON.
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
		pb, err := currency.ConvertToBase(item.Price, item.Currency, q.BaseCurrency, rates)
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

type Equivalent struct {
	ExpenseTitle     string  `json:"expense_title"`
	ExpensePrice     float64 `json:"expense_price"`
	ExpenseCurrency  string  `json:"expense_currency"`
	ExpensePriceBase float64 `json:"expense_price_base"`
	ExpenseCreatedAt int64   `json:"expense_created_at"`
	Count            int64   `json:"count"`
	// IsBest marks the expense with the highest count for this wish,
	// i.e. the cheapest regular expense relative to the wish price.
	IsBest bool `json:"is_best"`
}

type WishEquivalent struct {
	WishTitle     string       `json:"wish_title"`
	WishPrice     float64      `json:"wish_price"`
	WishCurrency  string       `json:"wish_currency"`
	WishPriceBase float64      `json:"wish_price_base"`
	WishCreatedAt int64        `json:"wish_created_at"`
	Equivalents   []Equivalent `json:"equivalents"`
}

type CalculateResult struct {
	BaseCurrency string           `json:"base_currency"`
	Wishes       []WishEquivalent `json:"wishes"`
	Page         int              `json:"page"`
	PageSize     int              `json:"page_size"`
	TotalWishes  int              `json:"total_wishes"`
	HasNext      bool             `json:"has_next"`
}

func (u *ItemListUsecase) Calculate(ctx context.Context, userID uuid.UUID, q ListQuery) (*CalculateResult, error) {
	if err := u.requireUser(ctx, userID); err != nil {
		return nil, err
	}

	q = normalizeQuery(q)

	rates, _, err := u.fx.GetRates(ctx, q.BaseCurrency)
	if err != nil {
		return nil, err
	}

	wishes, err := u.items.ListItemsByUserAndType(ctx, userID, entity.Wish)
	if err != nil {
		return nil, err
	}

	expenses, err := u.items.ListItemsByUserAndType(ctx, userID, entity.Expense)
	if err != nil {
		return nil, err
	}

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
		BaseCurrency: q.BaseCurrency,
		Wishes:       make([]WishEquivalent, 0, end-start),
		Page:         q.Page,
		PageSize:     q.PageSize,
		TotalWishes:  totalWishes,
		HasNext:      q.Page*q.PageSize < totalWishes,
	}

	for _, row := range rows[start:end] {
		out.Wishes = append(out.Wishes, buildWishEquivalent(row, q.Sort, q.Dir))
	}

	return out, nil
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

// buildWishRows pairs every wish with its list of expense equivalents.
func (u *ItemListUsecase) buildWishRows(
	wishes, expenses []entity.Item,
	base string,
	rates map[string]float64,
) ([]calcWish, error) {
	rows := make([]calcWish, 0, len(wishes))

	for _, w := range wishes {
		wb, err := currency.ConvertToBase(w.Price, w.Currency, base, rates)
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

// buildEquivs converts each expense to base currency and computes how many
// units of that expense equal the wish price.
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

		eb, err := currency.ConvertToBase(e.Price, e.Currency, base, rates)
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

// normalizeQuery returns q with every unset or out-of-range field replaced
// by its default. Returning by value keeps callers' originals unchanged.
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

// itemLess is the single sort comparator shared by list(), sortWishRows(), and
// buildWishEquivalent(). Previously the same switch block was duplicated three times.
//
// Tie-breaker: older items first (stable, deterministic).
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
	default: // SortName
		if aTitle != bTitle {
			return (aTitle < bTitle) == asc
		}
	}

	// Stable tie-breaker: older item wins regardless of direction.
	return aDate.Before(bDate)
}
