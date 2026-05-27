package logger

import (
	"log/slog"
	"net/http"
	"time"

	"github.com/google/uuid"
)

// RequestMiddleware — HTTP-middleware, реализующий три задачи за один проход:
//
//  1. Генерирует уникальный request_id (или берёт X-Request-ID от upstream proxy)
//  2. Обогащает context логгером с привязанными полями (request_id, method, path, ip)
//  3. Логирует завершение запроса: статус, latency, bytes — для SLI/SLO
//
// Структура записи:
//
//	{
//	  "ts":"2024-01-15T10:30:00Z", "level":"INFO", "msg":"request",
//	  "request_id":"018e...", "method":"POST", "path":"/api/login",
//	  "status":200, "latency_ms":42, "bytes":128, "ip":"10.0.0.1", "component":"http"
//	}
func RequestMiddleware(log *slog.Logger) func(http.Handler) http.Handler {
	return func(next http.Handler) http.Handler {
		return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			start := time.Now()

			reqID := r.Header.Get("X-Request-ID")
			if reqID == "" {
				reqID = uuid.New().String()
			}
			w.Header().Set("X-Request-ID", reqID)

			ctx, reqLog := WithCtx(r.Context(), log, Fields{
				RequestID: reqID,
				Component: "http",
			})

			reqLog = reqLog.With(
				slog.String("method", r.Method),
				slog.String("path", r.URL.Path),
				slog.String("ip", realIP(r)),
			)
			// Обновляем логгер в контексте с HTTP-полями.
			ctx = storeLogger(ctx, reqLog)

			rw := &responseWriter{ResponseWriter: w, status: http.StatusOK}
			next.ServeHTTP(rw, r.WithContext(ctx))

			latency := time.Since(start)

			level := slog.LevelInfo
			switch {
			case rw.status >= 500:
				level = slog.LevelError
			case rw.status >= 400:
				level = slog.LevelWarn
			}

			reqLog.Log(ctx, level, "request",
				slog.Int("status", rw.status),
				slog.Int64("latency_ms", latency.Milliseconds()),
				slog.Int("bytes", rw.bytes),
			)
		})
	}
}

// responseWriter перехватывает статус и количество байт ответа.
type responseWriter struct {
	http.ResponseWriter
	status int
	bytes  int
}

func (rw *responseWriter) WriteHeader(status int) {
	rw.status = status
	rw.ResponseWriter.WriteHeader(status)
}

func (rw *responseWriter) Write(b []byte) (int, error) {
	n, err := rw.ResponseWriter.Write(b)
	rw.bytes += n
	return n, err
}

func realIP(r *http.Request) string {
	if ip := r.Header.Get("X-Real-IP"); ip != "" {
		return ip
	}
	if ip := r.Header.Get("X-Forwarded-For"); ip != "" {
		for i, c := range ip {
			if c == ',' {
				return ip[:i]
			}
		}
		return ip
	}
	host := r.RemoteAddr
	for i := len(host) - 1; i >= 0; i-- {
		if host[i] == ':' {
			return host[:i]
		}
	}
	return host
}
