package transport

import (
	"context"
	"encoding/json"
	"errors"
	"log/slog"
	"net/http"
	"strconv"
	"strings"

	"github.com/go-chi/chi/v5"
	"github.com/google/uuid"
	"mogu_pozvolit/internal/domain/entity"
	"mogu_pozvolit/internal/domain/usecase/dto"
	"mogu_pozvolit/internal/domain/usecase/item_list"
	"mogu_pozvolit/internal/domain/usecase/user"
	"mogu_pozvolit/internal/fx"
)

type Handlers struct {
	log   *slog.Logger
	users *user.UserUsecase
	items *item_list.ItemListUsecase
	fx    *fx.Service
}

func NewHandlers(log *slog.Logger, users *user.UserUsecase, items *item_list.ItemListUsecase, fxSvc *fx.Service) *Handlers {
	return &Handlers{log: log, users: users, items: items, fx: fxSvc}
}

func (h *Handlers) Register(w http.ResponseWriter, r *http.Request) {
	var body dto.CreateUserDTO

	if !h.readJSON(w, r, &body) {
		return
	}

	id, err := h.users.CreateUser(r.Context(), body)
	if err != nil {
		if isValidation(err) {
			h.jsonError(w, http.StatusBadRequest, err.Error())
			return
		}
		if strings.Contains(err.Error(), "UNIQUE") {
			h.jsonError(w, http.StatusConflict, "email already registered")
			return
		}
		h.log.Error("register", "err", err)
		h.jsonError(w, http.StatusInternalServerError, "internal error")
		return
	}
	h.json(w, http.StatusCreated, map[string]string{"id": id.String()})
}

type itemOut struct {
	ID        string  `json:"id"`
	Title     string  `json:"title"`
	Price     float64 `json:"price"`
	Currency  string  `json:"currency"`
	CreatedAt int64   `json:"created_at"`
	PriceBase float64 `json:"price_base"`
}

type listItemsResponse struct {
	Items    []itemOut `json:"items"`
	Page     int       `json:"page"`
	PageSize int       `json:"page_size"`
	Total    int       `json:"total"`
	HasNext  bool      `json:"has_next"`
}

func itemsToOut(items []entity.Item) []itemOut {
	out := make([]itemOut, 0, len(items))
	for _, it := range items {
		out = append(out, itemOut{
			ID:        it.ID.String(),
			Title:     it.Title,
			Price:     it.Price,
			Currency:  it.Currency,
			CreatedAt: it.CreatedAt.Unix(),
		})
	}
	return out
}

func (h *Handlers) enrichItemsBase(ctx context.Context, base string, items []entity.Item, outs []itemOut) error {
	if len(items) == 0 {
		return nil
	}
	rates, _, err := h.fx.GetRates(ctx, base)
	if err != nil {
		return err
	}
	for i := range items {
		b, err := fx.ConvertToBase(items[i].Price, items[i].Currency, base, rates)
		if err != nil {
			return err
		}
		outs[i].PriceBase = b
	}
	return nil
}

func (h *Handlers) AddWish(w http.ResponseWriter, r *http.Request) {
	h.addItem(w, r, h.items.AddWish)
}

func (h *Handlers) AddExpense(w http.ResponseWriter, r *http.Request) {
	h.addItem(w, r, h.items.AddExpense)
}

func (h *Handlers) addItem(w http.ResponseWriter, r *http.Request, fn func(context.Context, uuid.UUID, dto.AddItemDTO) (uuid.UUID, error)) {
	userID, ok := h.parseUserID(w, r)
	if !ok {
		return
	}
	var body dto.AddItemDTO
	if !h.readJSON(w, r, &body) {
		return
	}
	id, err := fn(r.Context(), userID, body)
	if err != nil {
		if item_list.IsUserNotFound(err) {
			h.jsonError(w, http.StatusNotFound, "user not found")
			return
		}
		if isValidation(err) {
			h.jsonError(w, http.StatusBadRequest, err.Error())
			return
		}
		h.log.Error("add item", "err", err)
		h.jsonError(w, http.StatusInternalServerError, "internal error")
		return
	}
	h.json(w, http.StatusCreated, map[string]string{"id": id.String()})
}

func (h *Handlers) ListWishes(w http.ResponseWriter, r *http.Request) {
	h.listItems(w, r, h.items.ListWishes)
}

func (h *Handlers) ListExpenses(w http.ResponseWriter, r *http.Request) {
	h.listItems(w, r, h.items.ListExpenses)
}

func (h *Handlers) listItems(
	w http.ResponseWriter,
	r *http.Request,
	fn func(context.Context, uuid.UUID, item_list.ListQuery) (item_list.ListResult, error),
) {
	userID, ok := h.parseUserID(w, r)
	if !ok {
		return
	}
	q := h.parseListQuery(r)
	res, err := fn(r.Context(), userID, q)
	if err != nil {
		if item_list.IsUserNotFound(err) {
			h.jsonError(w, http.StatusNotFound, "user not found")
			return
		}
		if errors.Is(err, fx.ErrUnsupportedCurrency) {
			h.jsonError(w, http.StatusBadRequest, "unsupported currency")
			return
		}
		h.log.Error("list items", "err", err)
		h.jsonError(w, http.StatusInternalServerError, "internal error")
		return
	}
	outs := itemsToOut(res.Items)
	if err := h.enrichItemsBase(r.Context(), q.BaseCurrency, res.Items, outs); err != nil {
		if errors.Is(err, fx.ErrUnsupportedCurrency) {
			h.jsonError(w, http.StatusBadRequest, "unsupported currency")
			return
		}
		h.log.Error("list items base", "err", err)
		h.jsonError(w, http.StatusInternalServerError, "internal error")
		return
	}

	hasNext := q.Page*q.PageSize < res.Total
	h.json(w, http.StatusOK, listItemsResponse{
		Items:    outs,
		Page:     q.Page,
		PageSize: q.PageSize,
		Total:    res.Total,
		HasNext:  hasNext,
	})
}

func (h *Handlers) parseListQuery(r *http.Request) item_list.ListQuery {
	q := item_list.ListQuery{
		Page:         1,
		PageSize:     5,
		Sort:         item_list.SortName,
		Dir:          "asc",
		BaseCurrency: "RUB",
	}
	qs := r.URL.Query()

	if v := qs.Get("page"); v != "" {
		if n, err := strconv.Atoi(v); err == nil && n > 0 {
			q.Page = n
		}
	}
	if v := qs.Get("pageSize"); v != "" {
		if n, err := strconv.Atoi(v); err == nil && n > 0 && n <= 50 {
			q.PageSize = n
		}
	}
	if v := qs.Get("sort"); v != "" {
		switch strings.ToLower(v) {
		case string(item_list.SortCost):
			q.Sort = item_list.SortCost
		case string(item_list.SortDate):
			q.Sort = item_list.SortDate
		case string(item_list.SortName):
			q.Sort = item_list.SortName
		}
	}
	if v := qs.Get("dir"); v != "" {
		if strings.ToLower(v) == "desc" {
			q.Dir = "desc"
		}
	}
	if v := qs.Get("base"); v != "" {
		q.BaseCurrency = strings.ToUpper(strings.TrimSpace(v))
	}

	return q
}

func (h *Handlers) Calculate(w http.ResponseWriter, r *http.Request) {
	userID, ok := h.parseUserID(w, r)
	if !ok {
		return
	}
	q := h.parseListQuery(r)
	res, err := h.items.Calculate(r.Context(), userID, q)
	if err != nil {
		if item_list.IsUserNotFound(err) {
			h.jsonError(w, http.StatusNotFound, "user not found")
			return
		}
		if errors.Is(err, fx.ErrUnsupportedCurrency) {
			h.jsonError(w, http.StatusBadRequest, "unsupported currency")
			return
		}
		h.log.Error("calculate", "err", err)
		h.jsonError(w, http.StatusInternalServerError, "internal error")
		return
	}
	h.json(w, http.StatusOK, res)
}

func (h *Handlers) Currencies(w http.ResponseWriter, r *http.Request) {
	base := strings.ToUpper(strings.TrimSpace(r.URL.Query().Get("base")))
	if base == "" {
		base = "RUB"
	}
	codes, err := h.items.SupportedCurrencies(r.Context(), base)
	if err != nil {
		h.log.Error("currencies", "err", err)
		h.jsonError(w, http.StatusBadGateway, "could not load currencies")
		return
	}
	h.json(w, http.StatusOK, map[string]any{"currencies": codes, "base": base})
}

func (h *Handlers) parseUserID(w http.ResponseWriter, r *http.Request) (uuid.UUID, bool) {
	s := chi.URLParam(r, "userID")
	id, err := uuid.Parse(s)
	if err != nil {
		h.jsonError(w, http.StatusBadRequest, "invalid user id")
		return uuid.Nil, false
	}
	return id, true
}

func (h *Handlers) readJSON(w http.ResponseWriter, r *http.Request, v any) bool {
	r.Body = http.MaxBytesReader(w, r.Body, 1<<20)
	dec := json.NewDecoder(r.Body)
	dec.DisallowUnknownFields()

	if err := dec.Decode(v); err != nil {
		h.jsonError(w, http.StatusBadRequest, "invalid json")

		return false
	}

	return true
}

func (h *Handlers) json(w http.ResponseWriter, status int, v any) {
	w.Header().Set("Content-Type", "application/json; charset=utf-8")
	w.WriteHeader(status)
	_ = json.NewEncoder(w).Encode(v)
}

func (h *Handlers) jsonError(w http.ResponseWriter, status int, msg string) {
	h.json(w, status, map[string]string{"error": msg})
}

func isValidation(err error) bool {
	if err == nil {
		return false
	}
	s := err.Error()

	//if errors.As(err, &ValidationError{})
	switch s {
	case dto.ErrFirstNameTooShort, dto.ErrSecondNameTooShort, dto.ErrInvalidEmail, dto.ErrPasswordTooShort,
		"title is required", "price must be positive", "currency is required":
		return true
	default:
		return false
	}
}
