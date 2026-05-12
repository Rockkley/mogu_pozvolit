package item_list

import (
	"context"
	"errors"
	"fmt"
	"math"
	"mogu_pozvolit/internal/domain/currency"
	"sort"
	"time"

	"github.com/google/uuid"
	"mogu_pozvolit/internal/domain/apperrors"
	"mogu_pozvolit/internal/domain/entity"
	"mogu_pozvolit/internal/domain/port"
	"mogu_pozvolit/internal/domain/usecase/dto"
	"mogu_pozvolit/internal/repository"
)

// ItemListUsecase depends on port.RateProvider, not *fx.Service (DIP).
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

func (u *ItemListUsecase) deleteItem(ctx context.Context, userID uuid.UUID, itemID uuid.UUID) error {
	if err := u.requireUser(ctx, userID); err != nil {
		return err
	}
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

	page, pageSize, sortKey, dir, base := normalizeQuery(q)

	items, err := u.items.ListItemsByUserAndType(ctx, userID, typ)
	if err != nil {
		return ListResult{}, err
	}
	total := len(items)

	// Fetch rates once for both sorting-by-cost and PriceBase enrichment.
	rates, _, err := u.fx.GetRates(ctx, base)
	if err != nil {
		return ListResult{}, err
	}

	// Pair each item with its base price to keep them in sync during sort.
	type pair struct {
		item      entity.Item
		priceBase float64
	}
	pairs := make([]pair, len(items))
	for i, item := range items {
		pb, err := currency.ConvertToBase(item.Price, item.Currency, base, rates)
		if err != nil {
			return ListResult{}, err
		}
		pairs[i] = pair{item: item, priceBase: pb}
	}

	sort.SliceStable(pairs, func(i, j int) bool {
		a, b := pairs[i], pairs[j]
		switch sortKey {
		case SortCost:
			if a.priceBase != b.priceBase {
				if dir == "desc" {
					return a.priceBase > b.priceBase
				}
				return a.priceBase < b.priceBase
			}
		case SortDate:
			if !a.item.CreatedAt.Equal(b.item.CreatedAt) {
				if dir == "desc" {
					return a.item.CreatedAt.After(b.item.CreatedAt)
				}
				return a.item.CreatedAt.Before(b.item.CreatedAt)
			}
		default: // SortName
			if a.item.Title != b.item.Title {
				if dir == "desc" {
					return a.item.Title > b.item.Title
				}
				return a.item.Title < b.item.Title
			}
		}
		// Stable tie-breaker: older items first.
		return a.item.CreatedAt.Before(b.item.CreatedAt)
	})

	start := (page - 1) * pageSize
	if start >= len(pairs) {
		return ListResult{Items: []ItemResult{}, Total: total}, nil
	}
	end := start + pageSize
	if end > len(pairs) {
		end = len(pairs)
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

	page, pageSize, sortKey, dir, base := normalizeQuery(q)

	rates, _, err := u.fx.GetRates(ctx, base)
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

	rows := make([]calcWish, 0, len(wishes))
	for _, w := range wishes {
		wb, err := currency.ConvertToBase(w.Price, w.Currency, base, rates)
		if err != nil {
			return nil, err
		}
		ce := make([]calcEquiv, 0, len(expenses))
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
			ce = append(ce, calcEquiv{expense: e, priceBase: eb, count: int64(math.Round(wb / eb))})
		}
		rows = append(rows, calcWish{wish: w, priceBase: wb, equivs: ce})
	}

	sort.SliceStable(rows, func(i, j int) bool {
		switch sortKey {
		case SortCost:
			if rows[i].priceBase != rows[j].priceBase {
				if dir == "desc" {
					return rows[i].priceBase > rows[j].priceBase
				}
				return rows[i].priceBase < rows[j].priceBase
			}
		case SortDate:
			if !rows[i].wish.CreatedAt.Equal(rows[j].wish.CreatedAt) {
				if dir == "desc" {
					return rows[i].wish.CreatedAt.After(rows[j].wish.CreatedAt)
				}
				return rows[i].wish.CreatedAt.Before(rows[j].wish.CreatedAt)
			}
		default: // SortName
			if rows[i].wish.Title != rows[j].wish.Title {
				if dir == "desc" {
					return rows[i].wish.Title > rows[j].wish.Title
				}
				return rows[i].wish.Title < rows[j].wish.Title
			}
		}
		return rows[i].wish.CreatedAt.Before(rows[j].wish.CreatedAt)
	})

	totalWishes := len(rows)
	start := (page - 1) * pageSize
	if start > totalWishes {
		start = totalWishes
	}
	end := start + pageSize
	if end > totalWishes {
		end = totalWishes
	}
	pageRows := rows[start:end]

	out := &CalculateResult{
		BaseCurrency: base,
		Wishes:       make([]WishEquivalent, 0, len(pageRows)),
		Page:         page,
		PageSize:     pageSize,
		TotalWishes:  totalWishes,
		HasNext:      page*pageSize < totalWishes,
	}

	for _, row := range pageRows {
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
			switch sortKey {
			case SortCost:
				if positive[i].priceBase != positive[j].priceBase {
					if dir == "desc" {
						return positive[i].priceBase > positive[j].priceBase
					}
					return positive[i].priceBase < positive[j].priceBase
				}
			case SortDate:
				if !positive[i].expense.CreatedAt.Equal(positive[j].expense.CreatedAt) {
					if dir == "desc" {
						return positive[i].expense.CreatedAt.After(positive[j].expense.CreatedAt)
					}
					return positive[i].expense.CreatedAt.Before(positive[j].expense.CreatedAt)
				}
			default:
				if positive[i].expense.Title != positive[j].expense.Title {
					if dir == "desc" {
						return positive[i].expense.Title > positive[j].expense.Title
					}
					return positive[i].expense.Title < positive[j].expense.Title
				}
			}
			return positive[i].expense.CreatedAt.Before(positive[j].expense.CreatedAt)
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

		out.Wishes = append(out.Wishes, WishEquivalent{
			WishTitle:     row.wish.Title,
			WishPrice:     row.wish.Price,
			WishCurrency:  row.wish.Currency,
			WishPriceBase: row.priceBase,
			WishCreatedAt: row.wish.CreatedAt.Unix(),
			Equivalents:   equivOut,
		})
	}

	return out, nil
}

// ── Currencies ───────────────────────────────────────────────────────────────

func (u *ItemListUsecase) SupportedCurrencies(ctx context.Context, base string) ([]string, error) {
	if base == "" {
		base = "RUB"
	}
	return u.fx.SupportedCurrencies(ctx, base)
}

// ── Helpers ───────────────────────────────────────────────────────────────────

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

func normalizeQuery(q ListQuery) (page, pageSize int, sortKey SortKey, dir, base string) {
	page = q.Page
	if page < 1 {
		page = 1
	}
	pageSize = q.PageSize
	if pageSize < 1 {
		pageSize = 5
	}
	sortKey = q.Sort
	if sortKey == "" {
		sortKey = SortName
	}
	dir = q.Dir
	if dir != "desc" {
		dir = "asc"
	}
	base = q.BaseCurrency
	if base == "" {
		base = "RUB"
	}
	return
}
