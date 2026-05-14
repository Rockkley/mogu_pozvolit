package handlers

import (
	"encoding/json"
	"errors"
	"github.com/google/uuid"
	"log"
	"mogu_pozvolit/internal/domain/apperrors"
	"mogu_pozvolit/internal/domain/usecase/item_list"
	"mogu_pozvolit/internal/transport"
	"net/http"
	"strconv"
	"strings"
)

// ownerID returns the userID set by AuthMiddleware (already validated by OwnershipMiddleware).
// Returns false and writes an error response if not present.
func OwnerID(w http.ResponseWriter, r *http.Request) (uuid.UUID, bool) {
	id, ok := transport.userIDFromCtx(r)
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

	log.Println(op, "err", err, "path", r.URL.Path)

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

// isValidation returns true if err is a *apperrors.ValidationError.
// Uses errors.As — works correctly through fmt.Errorf wrapping.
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

// jsonError is a package-level helper used by middleware before Handlers is available.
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
