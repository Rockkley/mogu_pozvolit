package item_list

import (
	"context"
	"errors"
	"fmt"
	"math"
	"mogu_pozvolit/internal/domain/port"
	"sort"
	"time"

	"github.com/google/uuid"
	"mogu_pozvolit/internal/domain/entity"
	"mogu_pozvolit/internal/domain/usecase/dto"
	"mogu_pozvolit/internal/fx"
	"mogu_pozvolit/internal/repository"
)

type ItemListUsecase struct {
	items repository.ItemRepositoryInterface
	users repository.UserRepositoryInterface
	fx    port.RateProvider
}

func NewItemListUsecase(items repository.ItemRepositoryInterface, users repository.UserRepositoryInterface, fxSvc *fx.Service) *ItemListUsecase {
	return &ItemListUsecase{items: items, users: users, fx: fxSvc}
}

// Add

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

	ok, err := u.users.UserExists(ctx, userID)

	if err != nil {
		return uuid.Nil, err
	}

	if !ok {
		return uuid.Nil, errUserNotFound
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

type ListResult struct {
	Items []entity.Item
	Total int
}

func (u *ItemListUsecase) ListWishes(ctx context.Context, userID uuid.UUID, q ListQuery) (ListResult, error) {
	return u.list(ctx, userID, entity.Wish, q)
}

func (u *ItemListUsecase) ListExpenses(ctx context.Context, userID uuid.UUID, q ListQuery) (ListResult, error) {
	return u.list(ctx, userID, entity.Expense, q)
}

func (u *ItemListUsecase) list(ctx context.Context, userID uuid.UUID, typ entity.ItemType, q ListQuery) (ListResult, error) {
	ok, err := u.users.UserExists(ctx, userID)
	if err != nil {
		return ListResult{}, err
	}
	if !ok {
		return ListResult{}, errUserNotFound
	}

	page := q.Page
	if page < 1 {
		page = 1
	}
	pageSize := q.PageSize
	if pageSize < 1 {
		pageSize = 5
	}

	sortKey := q.Sort
	if sortKey == "" {
		sortKey = SortName
	}
	dir := q.Dir
	if dir != "desc" {
		dir = "asc"
	}
	base := q.BaseCurrency
	if base == "" {
		base = "RUB"
	}

	items, err := u.items.ListItemsByUserAndType(ctx, userID, typ)
	if err != nil {
		return ListResult{}, err
	}
	total := len(items)

	if sortKey == SortCost {
		rates, _, err := u.fx.GetRates(ctx, base)
		if err != nil {
			return ListResult{}, err
		}
		costs := make([]float64, len(items))
		for i := range items {
			c, err := fx.ConvertToBase(items[i].Price, items[i].Currency, base, rates)
			if err != nil {
				return ListResult{}, err
			}
			costs[i] = c
		}
		sort.SliceStable(items, func(i, j int) bool {
			if dir == "desc" {
				if costs[i] != costs[j] {
					return costs[i] > costs[j]
				}
			} else {
				if costs[i] != costs[j] {
					return costs[i] < costs[j]
				}
			}
			// Tie-breakers for stable UX.
			if items[i].Title != items[j].Title {
				return items[i].Title < items[j].Title
			}
			return items[i].CreatedAt.Before(items[j].CreatedAt)
		})
	} else if sortKey == SortDate {
		sort.SliceStable(items, func(i, j int) bool {
			if dir == "desc" {
				if !items[i].CreatedAt.Equal(items[j].CreatedAt) {
					return items[i].CreatedAt.After(items[j].CreatedAt)
				}
			} else {
				if !items[i].CreatedAt.Equal(items[j].CreatedAt) {
					return items[i].CreatedAt.Before(items[j].CreatedAt)
				}
			}
			if items[i].Title != items[j].Title {
				return items[i].Title < items[j].Title
			}
			return items[i].ID.String() < items[j].ID.String()
		})
	} else {
		// SortName
		sort.SliceStable(items, func(i, j int) bool {
			if dir == "desc" {
				if items[i].Title != items[j].Title {
					return items[i].Title > items[j].Title
				}
			} else {
				if items[i].Title != items[j].Title {
					return items[i].Title < items[j].Title
				}
			}
			return items[i].CreatedAt.Before(items[j].CreatedAt)
		})
	}

	start := (page - 1) * pageSize
	if start >= len(items) {
		return ListResult{Items: []entity.Item{}, Total: total}, nil
	}
	end := start + pageSize
	if end > len(items) {
		end = len(items)
	}
	return ListResult{Items: items[start:end], Total: total}, nil
}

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

var errUserNotFound = errors.New("user not found")

func (u *ItemListUsecase) SupportedCurrencies(ctx context.Context, base string) ([]string, error) {
	if base == "" {
		base = "RUB"
	}
	return u.fx.SupportedCurrencies(ctx, base)
}

func (u *ItemListUsecase) Calculate(ctx context.Context, userID uuid.UUID, q ListQuery) (*CalculateResult, error) {
	ok, err := u.users.UserExists(ctx, userID)
	if err != nil {
		return nil, err
	}
	if !ok {
		return nil, errUserNotFound
	}

	page := q.Page
	if page < 1 {
		page = 1
	}
	pageSize := q.PageSize
	if pageSize < 1 {
		pageSize = 5
	}
	sortKey := q.Sort
	if sortKey == "" {
		sortKey = SortName
	}
	dir := q.Dir
	if dir != "desc" {
		dir = "asc"
	}
	base := q.BaseCurrency
	if base == "" {
		base = "RUB"
	}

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
		wb, err := fx.ConvertToBase(w.Price, w.Currency, base, rates)
		if err != nil {
			return nil, err
		}
		ce := make([]calcEquiv, 0, len(expenses))
		for _, e := range expenses {
			if e.Price <= 0 {
				continue
			}
			eb, err := fx.ConvertToBase(e.Price, e.Currency, base, rates)
			if err != nil {
				return nil, err
			}
			if eb <= 0 {
				continue
			}
			cnt := int64(math.Round(wb / eb))
			ce = append(ce, calcEquiv{expense: e, priceBase: eb, count: cnt})
		}
		rows = append(rows, calcWish{wish: w, priceBase: wb, equivs: ce})
	}

	// Sort wishes
	sort.SliceStable(rows, func(i, j int) bool {
		switch sortKey {
		case SortCost:
			if dir == "desc" {
				if rows[i].priceBase != rows[j].priceBase {
					return rows[i].priceBase > rows[j].priceBase
				}
			} else {
				if rows[i].priceBase != rows[j].priceBase {
					return rows[i].priceBase < rows[j].priceBase
				}
			}
		case SortDate:
			if dir == "desc" {
				if !rows[i].wish.CreatedAt.Equal(rows[j].wish.CreatedAt) {
					return rows[i].wish.CreatedAt.After(rows[j].wish.CreatedAt)
				}
			} else {
				if !rows[i].wish.CreatedAt.Equal(rows[j].wish.CreatedAt) {
					return rows[i].wish.CreatedAt.Before(rows[j].wish.CreatedAt)
				}
			}
		default: // SortName
			if dir == "desc" {
				if rows[i].wish.Title != rows[j].wish.Title {
					return rows[i].wish.Title > rows[j].wish.Title
				}
			} else {
				if rows[i].wish.Title != rows[j].wish.Title {
					return rows[i].wish.Title < rows[j].wish.Title
				}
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
	hasNext := page*pageSize < totalWishes

	out := &CalculateResult{
		BaseCurrency: base,
		Wishes:       make([]WishEquivalent, 0, len(pageRows)),
		Page:         page,
		PageSize:     pageSize,
		TotalWishes:  totalWishes,
		HasNext:      hasNext,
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
				if dir == "desc" {
					if positive[i].priceBase != positive[j].priceBase {
						return positive[i].priceBase > positive[j].priceBase
					}
				} else {
					if positive[i].priceBase != positive[j].priceBase {
						return positive[i].priceBase < positive[j].priceBase
					}
				}
			case SortDate:
				if dir == "desc" {
					if !positive[i].expense.CreatedAt.Equal(positive[j].expense.CreatedAt) {
						return positive[i].expense.CreatedAt.After(positive[j].expense.CreatedAt)
					}
				} else {
					if !positive[i].expense.CreatedAt.Equal(positive[j].expense.CreatedAt) {
						return positive[i].expense.CreatedAt.Before(positive[j].expense.CreatedAt)
					}
				}
			default:
				if dir == "desc" {
					if positive[i].expense.Title != positive[j].expense.Title {
						return positive[i].expense.Title > positive[j].expense.Title
					}
				} else {
					if positive[i].expense.Title != positive[j].expense.Title {
						return positive[i].expense.Title < positive[j].expense.Title
					}
				}
			}
			return positive[i].expense.CreatedAt.Before(positive[j].expense.CreatedAt)
		})

		equivOut := make([]Equivalent, 0, len(positive))
		bestMarked := false
		for _, e := range positive {
			isBest := false
			if !bestMarked && maxCnt >= 0 && e.count == maxCnt {
				isBest = true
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

func IsUserNotFound(err error) bool {
	return errors.Is(err, errUserNotFound)
}
