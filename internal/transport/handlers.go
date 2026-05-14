package transport

import (
	"context"
	"errors"
	"log/slog"
	"mogu_pozvolit/internal/domain/usecase"
	"mogu_pozvolit/internal/transport/response"
	"net/http"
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
	users usecase.UserService
	auth  usecase.AuthService
	items usecase.ItemListService
}

func NewHandlers(log *slog.Logger, users usecase.UserService, auth usecase.AuthService, items usecase.ItemListService) *Handlers {
	return &Handlers{log: log, users: users, auth: auth, items: items}
}

// ── Item endpoints ────────────────────────────────────────────────────────────

func (h *Handlers) AddWish(w http.ResponseWriter, r *http.Request) {
	h.addItem(w, r, h.items.AddWish)
}

func (h *Handlers) AddExpense(w http.ResponseWriter, r *http.Request) {
	h.addItem(w, r, h.items.AddExpense)
}

func (h *Handlers) addItem(w http.ResponseWriter, r *http.Request,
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
			transport.JsonError(w, http.StatusBadRequest, err.Error())

			return
		}

		if errors.Is(err, apperrors.ErrUserNotFound) {
			transport.JsonError(w, http.StatusNotFound, "user not found")

			return
		}
		h.log.Error("add item", "err", err)
		transport.JsonError(w, http.StatusInternalServerError, "internal error")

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

func (h *Handlers) listItems(w http.ResponseWriter, r *http.Request,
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

	outs := make([]response.ItemOut, len(res.Items))
	for i, r := range res.Items {
		outs[i] = response.ItemOut{
			ID:        r.Item.ID.String(),
			Title:     r.Item.Title,
			Price:     r.Item.Price,
			Currency:  r.Item.Currency,
			CreatedAt: r.Item.CreatedAt.Unix(),
			PriceBase: r.PriceBase, // already converted by usecase
		}
	}

	h.json(w, http.StatusOK, response.ListResponse{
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
		transport.JsonError(w, http.StatusBadRequest, "invalid item id")
		return
	}
	if err := fn(r.Context(), userID, itemID); err != nil {
		if errors.Is(err, apperrors.ErrItemNotFound) {
			transport.JsonError(w, http.StatusNotFound, "item not found")
			return
		}
		if errors.Is(err, apperrors.ErrUserNotFound) {
			transport.JsonError(w, http.StatusNotFound, "user not found")
			return
		}
		h.log.Error("delete item", "err", err)
		transport.JsonError(w, http.StatusInternalServerError, "internal error")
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
		transport.JsonError(w, http.StatusBadGateway, "could not load currencies")
		return
	}
	h.json(w, http.StatusOK, map[string]any{"currencies": codes, "base": base})
}
