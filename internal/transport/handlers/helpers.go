package handlers

import (
	"encoding/json"
	"errors"
	"log/slog"
	"net/http"
	"strconv"
	"strings"

	"github.com/google/uuid"
	"mogu_pozvolit/internal/domain/apperrors"
	"mogu_pozvolit/internal/domain/usecase/item_list"
)

// OwnerID возвращает userID, установленный AuthMiddleware.
// Если ID не найден — записывает 401 и возвращает false.
// Вызывающий код должен просто вернуться, не писать второй ответ.
func OwnerID(w http.ResponseWriter, r *http.Request) (uuid.UUID, bool) {
	id, ok := userIDFromCtx(r)
	if !ok {
		JsonError(w, http.StatusUnauthorized, "unauthenticated")
		return uuid.Nil, false
	}
	return id, true
}

func HandleItemError(w http.ResponseWriter, r *http.Request, err error, op string) {
	if errors.Is(err, apperrors.ErrUserNotFound) {
		JsonError(w, http.StatusNotFound, "user not found")
		return
	}
	if errors.Is(err, apperrors.ErrUnsupportedCurrency) {
		JsonError(w, http.StatusBadRequest, "unsupported currency")
		return
	}
	// Единый структурированный лог через slog, как во всём остальном проекте.
	slog.Error(op, "err", err, "path", r.URL.Path)
	JsonError(w, http.StatusInternalServerError, "internal error")
}

func ReadJSON(w http.ResponseWriter, r *http.Request, v any) bool {
	r.Body = http.MaxBytesReader(w, r.Body, 1<<20) // 1 MB limit
	dec := json.NewDecoder(r.Body)
	dec.DisallowUnknownFields()

	if err := dec.Decode(v); err != nil {
		JsonError(w, http.StatusBadRequest, "invalid json")
		return false
	}
	return true
}

// IsValidation возвращает true если err — *apperrors.ValidationError.
// Работает через fmt.Errorf-обёртки благодаря errors.As.
func IsValidation(err error) bool {
	var ve *apperrors.ValidationError
	return errors.As(err, &ve)
}

func ParseListQuery(r *http.Request) item_list.ListQuery {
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

func JsonError(w http.ResponseWriter, status int, msg string) {
	w.Header().Set("Content-Type", "application/json; charset=utf-8")
	w.WriteHeader(status)
	_ = json.NewEncoder(w).Encode(map[string]string{"error": msg})
}

func Json(w http.ResponseWriter, status int, v any) {
	w.Header().Set("Content-Type", "application/json; charset=utf-8")
	w.WriteHeader(status)
	_ = json.NewEncoder(w).Encode(v)
}
