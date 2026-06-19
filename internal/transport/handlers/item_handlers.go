package handlers

import (
	"context"
	"encoding/json"
	"errors"
	"github.com/go-chi/chi/v5"
	"github.com/google/uuid"
	"log/slog"
	"mogu_pozvolit/internal/domain/apperrors"
	"mogu_pozvolit/internal/domain/usecase"
	"mogu_pozvolit/internal/domain/usecase/dto"
	"mogu_pozvolit/internal/domain/usecase/item_list"
	"mogu_pozvolit/internal/importer"
	importerErrors "mogu_pozvolit/internal/importer/errors"
	"mogu_pozvolit/internal/transport/response"
	"net/http"
	"strings"
)

type ItemHandlers struct {
	itemUseCase usecase.ItemListService
	log         *slog.Logger
	importer    *importer.Service
}

func NewItemHandlers(itemUC usecase.ItemListService, importer *importer.Service, log *slog.Logger) *ItemHandlers {
	return &ItemHandlers{itemUseCase: itemUC, log: log}
}

func (h *ItemHandlers) AddWish(w http.ResponseWriter, r *http.Request) {
	h.addItem(w, r, h.itemUseCase.AddWish)
}

func (h *ItemHandlers) AddExpense(w http.ResponseWriter, r *http.Request) {
	h.addItem(w, r, h.itemUseCase.AddExpense)
}

func (h *ItemHandlers) addItem(
	w http.ResponseWriter,
	r *http.Request,
	fn func(context.Context, uuid.UUID, dto.AddItemDTO) (uuid.UUID, error),
) {
	userID, ok := OwnerID(w, r)
	if !ok {
		return
	}

	var body dto.AddItemDTO
	if !ReadJSON(w, r, &body) {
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

func (h *ItemHandlers) listItems(
	w http.ResponseWriter,
	r *http.Request,
	fn func(context.Context, uuid.UUID, item_list.ListQuery) (item_list.ListResult, error),
) {
	userID, ok := OwnerID(w, r)
	if !ok {
		return
	}

	q := ParseListQuery(r)

	res, err := fn(r.Context(), userID, q)
	if err != nil {
		HandleItemError(w, r, err, "list items")
		return
	}

	outs := make([]response.ItemOut, len(res.Items))
	for i, it := range res.Items {
		outs[i] = response.ItemOut{
			ID:          it.Item.ID.String(),
			Title:       it.Item.Title,
			Price:       it.Item.Price,
			Currency:    it.Item.Currency,
			CreatedAt:   it.Item.CreatedAt.Unix(),
			PriceBase:   it.PriceBase,
			ExpenseKind: string(it.Item.ExpenseKind),
			Category:    string(it.Item.Category),
			Period:      string(it.Item.Period),
			PeriodDays:  it.Item.PeriodDays,
			Source:      string(it.Item.Source),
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

func (h *ItemHandlers) deleteItem(
	w http.ResponseWriter,
	r *http.Request,
	fn func(context.Context, uuid.UUID, uuid.UUID) error,
) {
	userID, ok := OwnerID(w, r)
	if !ok {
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
		return
	}

	q := ParseListQuery(r)
	tab := parseExpenseTab(r)

	res, err := h.itemUseCase.CalculateWithTab(r.Context(), userID, item_list.CalculateQuery{
		ListQuery: q,
		Tab:       tab,
	})
	if err != nil {
		HandleItemError(w, r, err, "calculate")
		return
	}

	Json(w, http.StatusOK, res)
}

// Currencies returns the list of supported currency codes for the given base,
// plus the exchange-rate map (1 base = rates[target] units of target).
// The rates map lets the frontend convert user-entered amounts locally without
// a round-trip through the backend (used by the financial audit screen).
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

	// GetRates is already cached by the fx.Service (singleflight + SQLite store),
	// so this second call is virtually free — it hits the store, not the network.
	rates, ratesErr := h.itemUseCase.GetExchangeRates(r.Context(), base)
	if ratesErr != nil {
		// Rates are best-effort: return empty map rather than failing the whole request.
		h.log.Warn("currencies: could not load rates", "base", base, "err", ratesErr)
		rates = map[string]float64{}
	}

	Json(w, http.StatusOK, map[string]any{
		"currencies": codes,
		"base":       base,
		"rates":      rates,
	})
}

func (h *ItemHandlers) ImportWish(w http.ResponseWriter, r *http.Request) {
	var req dto.ImportWishRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		JsonError(w, http.StatusBadRequest, "invalid request body")
		return
	}
	if err := req.Validate(); err != nil {
		JsonError(w, http.StatusBadRequest, err.Error())
		return
	}

	product, err := h.importer.Import(r.Context(), req.URL)
	if err != nil {
		switch {
		case errors.Is(err, importerErrors.ErrUnsupportedMarketplace):
			JsonError(w, http.StatusBadRequest,
				"unsupported marketplace. Supported: ozon.ru, wildberries.ru")
		case errors.Is(err, importerErrors.ErrAccessDenied):
			JsonError(w, http.StatusBadGateway,
				"marketplace blocked the request. Try again later or paste data manually.")
		case errors.Is(err, importerErrors.ErrProductNotFound):
			JsonError(w, http.StatusNotFound, "product not found at this URL")
		default:
			JsonError(w, http.StatusUnprocessableEntity,
				"could not extract product data: "+err.Error())
		}
		return
	}

	Json(w, http.StatusOK, product)
}

// parseExpenseTab reads the ?tab= query param, defaulting to "all".
func parseExpenseTab(r *http.Request) item_list.ExpenseTab {
	switch strings.ToLower(r.URL.Query().Get("tab")) {
	case string(item_list.TabOneTime):
		return item_list.TabOneTime
	case string(item_list.TabRecurring):
		return item_list.TabRecurring
	default:
		return item_list.TabAll
	}
}
