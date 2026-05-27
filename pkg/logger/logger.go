// Package logger реализует продакшен-готовую систему логирования для mogu_pozvolit.
//
// Архитектура (сверху вниз):
//
//	[HTTP Request]
//	     │
//	[RequestMiddleware] → генерирует request_id, пишет логгер в context
//	     │
//	[slog.Logger + scrubHandler] → маскирует PII
//	     │
//	[asyncHandler (ring buffer 8192)] → неблокирующий транспорт
//	     │
//	[slog.JSONHandler → stdout] → Promtail собирает → Loki → Grafana
//
// Принципы:
//   - Единственная точка создания логгера (SRP)
//   - Логгер передаётся через context — нет глобального состояния (DIP)
//   - asyncHandler никогда не блокирует hot path
//   - OTel-совместимые поля (trace_id, span_id) зарезервированы для будущего
package logger

import (
	"context"
	"io"
	"log/slog"
	"os"
)

// ctxKey — приватный тип ключа, исключает коллизии с другими пакетами.
type ctxKey struct{}

// Fields — набор полей контекста запроса.
// Добавление нового поля = новое поле здесь + строка в fieldsToAttrs.
type Fields struct {
	RequestID string
	UserID    string
	SessionID string
	TraceID   string // зарезервировано для OTel
	SpanID    string // зарезервировано для OTel
	Component string
	Operation string
}

// Config задаёт параметры логгера.
type Config struct {
	Level     slog.Level
	AddSource bool   // file:line — только для dev
	Format    string // "json" | "text"
	Output    io.Writer
}

// New создаёт корневой slog.Logger.
// Цепочка: scrubHandler → asyncHandler → JSONHandler(stdout).
func New(cfg Config) *slog.Logger {
	if cfg.Output == nil {
		cfg.Output = os.Stdout
	}

	opts := &slog.HandlerOptions{
		Level:       cfg.Level,
		AddSource:   cfg.AddSource,
		ReplaceAttr: replaceAttr,
	}

	var base slog.Handler

	if cfg.Format == "text" {
		base = slog.NewTextHandler(cfg.Output, opts)
	} else {
		base = slog.NewJSONHandler(cfg.Output, opts)
	}

	scrubbed := newScrubHandler(base)
	async := newAsyncHandler(scrubbed, 8192)

	return slog.New(async)
}

// WithCtx возвращает дочерний логгер с полями из Fields, сохранённый в context.
// Используется в middleware — один вызов на запрос.
func WithCtx(ctx context.Context, log *slog.Logger, f Fields) (context.Context, *slog.Logger) {
	attrs := fieldsToAttrs(f)
	var child *slog.Logger
	if len(attrs) > 0 {
		child = log.With(attrs...)
	} else {
		child = log
	}
	return storeLogger(ctx, child), child
}

// storeLogger записывает логгер в context (внутренний хелпер).
func storeLogger(ctx context.Context, log *slog.Logger) context.Context {
	return context.WithValue(ctx, ctxKey{}, log)
}

// FromCtx извлекает логгер из контекста.
// Никогда не возвращает nil — если логгер не установлен, возвращает slog.Default().
func FromCtx(ctx context.Context) *slog.Logger {
	if l, ok := ctx.Value(ctxKey{}).(*slog.Logger); ok && l != nil {
		return l
	}
	return slog.Default()
}

// WithOperation добавляет поле operation к логгеру в контексте.
// Удобно для вложенных вызовов usecase → repository.
func WithOperation(ctx context.Context, op string) context.Context {
	log := FromCtx(ctx).With(slog.String("operation", op))
	return storeLogger(ctx, log)
}

// WithComponent добавляет поле component к логгеру в контексте.
func WithComponent(ctx context.Context, component string) context.Context {
	log := FromCtx(ctx).With(slog.String("component", component))
	return storeLogger(ctx, log)
}

// WithUserID добавляет user_id к логгеру в контексте.
// Вызывается из AuthMiddleware после валидации токена.
func WithUserID(ctx context.Context, userID string) context.Context {
	log := FromCtx(ctx).With(slog.String("user_id", userID))
	return storeLogger(ctx, log)
}

func fieldsToAttrs(f Fields) []any {
	var attrs []any
	appendStr := func(key, val string) {
		if val != "" {
			attrs = append(attrs, slog.String(key, val))
		}
	}
	appendStr("request_id", f.RequestID)
	appendStr("user_id", f.UserID)
	appendStr("session_id", f.SessionID)
	appendStr("trace_id", f.TraceID)
	appendStr("span_id", f.SpanID)
	appendStr("component", f.Component)
	appendStr("operation", f.Operation)
	return attrs
}

// replaceAttr нормализует имена встроенных атрибутов slog к стандарту проекта.
func replaceAttr(_ []string, a slog.Attr) slog.Attr {
	switch a.Key {
	case slog.TimeKey:
		a.Key = "ts"
	case slog.LevelKey:
		a.Key = "level"
	case slog.MessageKey:
		a.Key = "msg"
	case slog.SourceKey:
		a.Key = "src"
	}
	return a
}
