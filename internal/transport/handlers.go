package transport

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"log/slog"
	"net/http"
	"strconv"
	"strings"

	"github.com/go-chi/chi/v5"
	"github.com/google/uuid"
	"mogu_pozvolit/internal/domain/apperrors"
	"mogu_pozvolit/internal/domain/usecase/dto"
	"mogu_pozvolit/internal/domain/usecase/item_list"
)

// ── Usecase interfaces ────────────────────────────────────────────────────────
// Handlers depend on these narrow interfaces, not on concrete usecase structs.
// This makes handlers fully testable with simple mocks.

type userRegistrar interface {
	CreateUser(ctx context.Context, d dto.CreateUserDTO) (uuid.UUID, error)
}

type userAuthenticator interface {
	Login(ctx context.Context, d dto.LoginDTO) (string, error)
	Logout(ctx context.Context, token string) error
}

type itemManager interface {
	AddWish(ctx context.Context, userID uuid.UUID, d dto.AddItemDTO) (uuid.UUID, error)
	AddExpense(ctx context.Context, userID uuid.UUID, d dto.AddItemDTO) (uuid.UUID, error)
	ListWishes(ctx context.Context, userID uuid.UUID, q item_list.ListQuery) (item_list.ListResult, error)
	ListExpenses(ctx context.Context, userID uuid.UUID, q item_list.ListQuery) (item_list.ListResult, error)
	DeleteWish(ctx context.Context, userID uuid.UUID, itemID uuid.UUID) error
	DeleteExpense(ctx context.Context, userID uuid.UUID, itemID uuid.UUID) error
	Calculate(ctx context.Context, userID uuid.UUID, q item_list.ListQuery) (*item_list.CalculateResult, error)
	SupportedCurrencies(ctx context.Context, base string) ([]string, error)
}

// ── Handlers ──────────────────────────────────────────────────────────────────

type Handlers struct {
	log   *slog.Logger
	users userRegistrar
	auth  userAuthenticator
	items itemManager
}

func NewHandlers(log *slog.Logger, users userRegistrar, auth userAuthenticator, items itemManager) *Handlers {
	return &Handlers{log: log, users: users, auth: auth, items: items}
}

// ── Auth endpoints ────────────────────────────────────────────────────────────

func (h *Handlers) Register(w http.ResponseWriter, r *http.Request) {
	var body dto.CreateUserDTO
	fmt.Println("register body:", r.Body)
	if !h.readJSON(w, r, &body) {
		return
	}

	id, err := h.users.CreateUser(r.Context(), body)
	if err != nil {
		if isValidation(err) {
			h.jsonError(w, http.StatusBadRequest, err.Error())

			return
		}

		if errors.Is(err, apperrors.ErrEmailTaken) {
			h.jsonError(w, http.StatusConflict, "email already registered")
			return
		}
		h.log.Error("register", "err", err)
		h.jsonError(w, http.StatusInternalServerError, "internal error")
		return
	}

	h.json(w, http.StatusCreated, map[string]string{"id": id.String()})
}

func (h *Handlers) Login(w http.ResponseWriter, r *http.Request) {
	var body dto.LoginDTO
	if !h.readJSON(w, r, &body) {
		return
	}

	token, err := h.auth.Login(r.Context(), body)
	if err != nil {
		if isValidation(err) {
			h.jsonError(w, http.StatusBadRequest, err.Error())
			return
		}
		if errors.Is(err, apperrors.ErrInvalidCredentials) {
			h.jsonError(w, http.StatusUnauthorized, "invalid email or password")
			return
		}
		h.log.Error("login", "err", err)
		h.jsonError(w, http.StatusInternalServerError, "internal error")
		return
	}

	h.json(w, http.StatusOK, map[string]string{"token": token})
}

func (h *Handlers) Logout(w http.ResponseWriter, r *http.Request) {
	token := extractBearer(r)
	if token == "" {
		h.jsonError(w, http.StatusUnauthorized, "missing or malformed token")
		return
	}
	// Logout is idempotent — we don't surface "token not found" errors.
	if err := h.auth.Logout(r.Context(), token); err != nil {
		h.log.Error("logout", "err", err)
	}
	w.WriteHeader(http.StatusNoContent)
}

// ── Item endpoints ────────────────────────────────────────────────────────────

func (h *Handlers) AddWish(w http.ResponseWriter, r *http.Request) {
	h.addItem(w, r, h.items.AddWish)
}

func (h *Handlers) AddExpense(w http.ResponseWriter, r *http.Request) {
	h.addItem(w, r, h.items.AddExpense)
}

func (h *Handlers) addItem(
	w http.ResponseWriter,
	r *http.Request,
	fn func(context.Context, uuid.UUID, dto.AddItemDTO) (uuid.UUID, error),
) {
	userID, ok := h.ownerID(w, r)
	if !ok {
		return
	}
	var body dto.AddItemDTO
	if !h.readJSON(w, r, &body) {
		return
	}
	id, err := fn(r.Context(), userID, body)
	if err != nil {
		if isValidation(err) {
			h.jsonError(w, http.StatusBadRequest, err.Error())
			return
		}
		if errors.Is(err, apperrors.ErrUserNotFound) {
			h.jsonError(w, http.StatusNotFound, "user not found")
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
	userID, ok := h.ownerID(w, r)
	if !ok {
		return
	}
	q := parseListQuery(r)
	res, err := fn(r.Context(), userID, q)
	if err != nil {
		h.handleItemError(w, r, err, "list items")
		return
	}

	type itemOut struct {
		ID        string  `json:"id"`
		Title     string  `json:"title"`
		Price     float64 `json:"price"`
		Currency  string  `json:"currency"`
		CreatedAt int64   `json:"created_at"`
		PriceBase float64 `json:"price_base"`
	}
	type listResponse struct {
		Items    []itemOut `json:"items"`
		Page     int       `json:"page"`
		PageSize int       `json:"page_size"`
		Total    int       `json:"total"`
		HasNext  bool      `json:"has_next"`
	}

	outs := make([]itemOut, len(res.Items))
	for i, r := range res.Items {
		outs[i] = itemOut{
			ID:        r.Item.ID.String(),
			Title:     r.Item.Title,
			Price:     r.Item.Price,
			Currency:  r.Item.Currency,
			CreatedAt: r.Item.CreatedAt.Unix(),
			PriceBase: r.PriceBase, // already converted by usecase
		}
	}

	h.json(w, http.StatusOK, listResponse{
		Items:    outs,
		Page:     q.Page,
		PageSize: q.PageSize,
		Total:    res.Total,
		HasNext:  q.Page*q.PageSize < res.Total,
	})
}

func (h *Handlers) DeleteWish(w http.ResponseWriter, r *http.Request) {
	h.deleteItem(w, r, h.items.DeleteWish)
}

func (h *Handlers) DeleteExpense(w http.ResponseWriter, r *http.Request) {
	h.deleteItem(w, r, h.items.DeleteExpense)
}

func (h *Handlers) deleteItem(
	w http.ResponseWriter,
	r *http.Request,
	fn func(context.Context, uuid.UUID, uuid.UUID) error,
) {
	userID, ok := h.ownerID(w, r)
	if !ok {
		return
	}
	itemIDStr := chi.URLParam(r, "itemID")
	itemID, err := uuid.Parse(itemIDStr)
	if err != nil {
		h.jsonError(w, http.StatusBadRequest, "invalid item id")
		return
	}
	if err := fn(r.Context(), userID, itemID); err != nil {
		if errors.Is(err, apperrors.ErrItemNotFound) {
			h.jsonError(w, http.StatusNotFound, "item not found")
			return
		}
		if errors.Is(err, apperrors.ErrUserNotFound) {
			h.jsonError(w, http.StatusNotFound, "user not found")
			return
		}
		h.log.Error("delete item", "err", err)
		h.jsonError(w, http.StatusInternalServerError, "internal error")
		return
	}
	w.WriteHeader(http.StatusNoContent)
}

func (h *Handlers) Calculate(w http.ResponseWriter, r *http.Request) {
	userID, ok := h.ownerID(w, r)
	if !ok {
		return
	}
	q := parseListQuery(r)
	res, err := h.items.Calculate(r.Context(), userID, q)
	if err != nil {
		h.handleItemError(w, r, err, "calculate")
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

// ── Helpers ───────────────────────────────────────────────────────────────────

// ownerID returns the userID set by AuthMiddleware (already validated by OwnershipMiddleware).
// Returns false and writes an error response if not present.
func (h *Handlers) ownerID(w http.ResponseWriter, r *http.Request) (uuid.UUID, bool) {
	id, ok := userIDFromCtx(r)
	if !ok {
		h.jsonError(w, http.StatusUnauthorized, "unauthenticated")
		return uuid.Nil, false
	}
	return id, true
}

func (h *Handlers) handleItemError(w http.ResponseWriter, r *http.Request, err error, op string) {
	if errors.Is(err, apperrors.ErrUserNotFound) {
		h.jsonError(w, http.StatusNotFound, "user not found")
		return
	}
	if errors.Is(err, apperrors.ErrUnsupportedCurrency) {
		h.jsonError(w, http.StatusBadRequest, "unsupported currency")
		return
	}
	h.log.Error(op, "err", err, "path", r.URL.Path)
	h.jsonError(w, http.StatusInternalServerError, "internal error")
}

func (h *Handlers) readJSON(w http.ResponseWriter, r *http.Request, v any) bool {
	r.Body = http.MaxBytesReader(w, r.Body, 1<<20) // 1 MB limit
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

// isValidation returns true if err is a *apperrors.ValidationError.
// Uses errors.As — works correctly through fmt.Errorf wrapping.
func isValidation(err error) bool {
	var ve *apperrors.ValidationError
	return errors.As(err, &ve)
}

func parseListQuery(r *http.Request) item_list.ListQuery {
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
		default:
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

// jsonError is a package-level helper used by middleware before Handlers is available.
func jsonError(w http.ResponseWriter, status int, msg string) {
	w.Header().Set("Content-Type", "application/json; charset=utf-8")
	w.WriteHeader(status)
	_ = json.NewEncoder(w).Encode(map[string]string{"error": msg})
}
