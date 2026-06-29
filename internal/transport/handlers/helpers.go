package handlers

import (
	"encoding/json"
	"errors"
	"log/slog"
	"net/http"
	"regexp"
	"strconv"
	"strings"

	"github.com/google/uuid"
	"mogu_pozvolit/internal/domain/apperrors"
	"mogu_pozvolit/internal/domain/usecase/item_list"
)

// currencyRe validates ISO 4217-like currency codes: 3–4 uppercase ASCII letters.
var currencyRe = regexp.MustCompile(`^[A-Z]{3,4}$`)

// maxPageSize is the hard upper bound accepted from the client.
const maxPageSize = 200

// OwnerID returns the userID set by AuthMiddleware.
// If not found, writes 401 and returns false — caller must return immediately.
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
	slog.Error(op, "err", err, "path", r.URL.Path)
	JsonError(w, http.StatusInternalServerError, "internal error")
}

// ReadJSON decodes JSON and rejects unknown fields.
// Use for all user-submitted data where extra fields may indicate a bug.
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

// ReadJSONPermissive decodes JSON without rejecting unknown fields.
// Use for external data sources whose schema may evolve independently
// (e.g. Telegram Login Widget payloads).
func ReadJSONPermissive(w http.ResponseWriter, r *http.Request, v any) bool {
	r.Body = http.MaxBytesReader(w, r.Body, 1<<20)
	if err := json.NewDecoder(r.Body).Decode(v); err != nil {
		JsonError(w, http.StatusBadRequest, "invalid json")
		return false
	}
	return true
}

// IsValidation returns true when err is *apperrors.ValidationError.
// Works through fmt.Errorf wrappers via errors.As.
func IsValidation(err error) bool {
	var ve *apperrors.ValidationError
	return errors.As(err, &ve)
}

func ParseListQuery(r *http.Request) item_list.ListQuery {
	q := item_list.ListQuery{
		Page:         1,
		PageSize:     20,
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
		if n, err := strconv.Atoi(v); err == nil && n > 0 && n <= maxPageSize {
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
	if v := strings.ToUpper(strings.TrimSpace(qs.Get("base"))); currencyRe.MatchString(v) {
		q.BaseCurrency = v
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
