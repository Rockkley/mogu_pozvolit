package handlers

import (
	"context"
	"errors"
	"github.com/go-chi/chi/v5"
	"github.com/google/uuid"
	"log/slog"
	"mogu_pozvolit/internal/domain/apperrors"
	"mogu_pozvolit/internal/domain/usecase"
	"mogu_pozvolit/internal/domain/usecase/dto"
	"mogu_pozvolit/internal/domain/usecase/item_list"
	"mogu_pozvolit/internal/transport/response"
	"net/http"
	"strings"
)

type ItemHandlers struct {
	itemUseCase usecase.ItemListService
	log         *slog.Logger
}

func NewItemHandlers(itemUC usecase.ItemListService, log *slog.Logger) *ItemHandlers {
	return &ItemHandlers{itemUseCase: itemUC, log: log}
}

func (h *ItemHandlers) AddWish(w http.ResponseWriter, r *http.Request) {
	h.addItem(w, r, h.itemUseCase.AddWish)
}

func (h *ItemHandlers) AddExpense(w http.ResponseWriter, r *http.Request) {
	h.addItem(w, r, h.itemUseCase.AddExpense)
}

func (h *ItemHandlers) addItem(w http.ResponseWriter, r *http.Request,
	fn func(context.Context, uuid.UUID, dto.AddItemDTO) (uuid.UUID, error),
) {
	userID, ok := OwnerID(w, r)

	if !ok {
		JsonError(w, http.StatusUnauthorized, "unauthorized")
		return
	}

	var body dto.AddItemDTO

	if !ReadJSON(w, r, &body) {
		JsonError(w, http.StatusBadRequest, "invalid request body")

		return
	}

	id, err := fn(r.Context(), userID, body)

	if err != nil {
		if IsValidation(err) {
			JsonError(w, http.StatusBadRequest, err.Error())

			return
		}

		if errors.Is(err, apperrors.ErrUserNotFound) {
			JsonError(w, http.StatusNotFound, "user not found")

			return
		}
		h.log.Error("add item", "err", err)
		JsonError(w, http.StatusInternalServerError, "internal error")

		return
	}

	Json(w, http.StatusCreated, map[string]string{"id": id.String()})
}

func (h *ItemHandlers) ListWishes(w http.ResponseWriter, r *http.Request) {
	h.listItems(w, r, h.itemUseCase.ListWishes)
}

func (h *ItemHandlers) ListExpenses(w http.ResponseWriter, r *http.Request) {
	h.listItems(w, r, h.itemUseCase.ListExpenses)
}

func (h *ItemHandlers) listItems(w http.ResponseWriter, r *http.Request,
	fn func(context.Context, uuid.UUID, item_list.ListQuery) (item_list.ListResult, error),
) {
	userID, ok := OwnerID(w, r)

	if !ok {
		JsonError(w, http.StatusUnauthorized, "unauthorized")
		return
	}

	q := ParseListQuery(r)

	res, err := fn(r.Context(), userID, q)

	if err != nil {
		HandleItemError(w, r, err, "list items")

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

	Json(w, http.StatusOK, response.ListResponse{
		Items:    outs,
		Page:     q.Page,
		PageSize: q.PageSize,
		Total:    res.Total,
		HasNext:  q.Page*q.PageSize < res.Total,
	})
}

func (h *ItemHandlers) DeleteWish(w http.ResponseWriter, r *http.Request) {
	h.deleteItem(w, r, h.itemUseCase.DeleteWish)
}

func (h *ItemHandlers) DeleteExpense(w http.ResponseWriter, r *http.Request) {
	h.deleteItem(w, r, h.itemUseCase.DeleteExpense)
}

func (h *ItemHandlers) deleteItem(w http.ResponseWriter, r *http.Request,
	fn func(context.Context, uuid.UUID, uuid.UUID) error) {
	userID, ok := OwnerID(w, r)

	if !ok {
		JsonError(w, http.StatusUnauthorized, "unauthorized")
		return
	}

	itemIDStr := chi.URLParam(r, "itemID")
	itemID, err := uuid.Parse(itemIDStr)

	if err != nil {
		JsonError(w, http.StatusBadRequest, "invalid item id")
		return
	}

	if err = fn(r.Context(), userID, itemID); err != nil {
		if errors.Is(err, apperrors.ErrItemNotFound) {
			JsonError(w, http.StatusNotFound, "item not found")

			return
		}

		if errors.Is(err, apperrors.ErrUserNotFound) {
			JsonError(w, http.StatusNotFound, "user not found")

			return
		}

		h.log.Error("delete item", "err", err)

		JsonError(w, http.StatusInternalServerError, "internal error")

		return
	}

	w.WriteHeader(http.StatusNoContent)
}

func (h *ItemHandlers) Calculate(w http.ResponseWriter, r *http.Request) {
	userID, ok := OwnerID(w, r)

	if !ok {
		JsonError(w, http.StatusUnauthorized, "unauthorized")
		return
	}

	q := ParseListQuery(r)
	res, err := h.itemUseCase.Calculate(r.Context(), userID, q)

	if err != nil {
		HandleItemError(w, r, err, "calculate")

		return
	}

	Json(w, http.StatusOK, res)
}

func (h *ItemHandlers) Currencies(w http.ResponseWriter, r *http.Request) {
	base := strings.ToUpper(strings.TrimSpace(r.URL.Query().Get("base")))

	if base == "" {
		base = "RUB"
	}

	codes, err := h.itemUseCase.SupportedCurrencies(r.Context(), base)

	if err != nil {
		h.log.Error("currencies", "err", err)
		JsonError(w, http.StatusBadGateway, "could not load currencies")

		return
	}

	Json(w, http.StatusOK, map[string]any{"currencies": codes, "base": base})
}
