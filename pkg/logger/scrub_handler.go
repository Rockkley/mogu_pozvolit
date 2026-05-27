package logger

import (
	"context"
	"log/slog"
	"strings"
)

// scrubHandler перехватывает все атрибуты перед записью и маскирует
// потенциально чувствительные данные (PII, секреты).
//
// Принцип работы:
//   - Проверяет ключ атрибута по sensitiveKeys (O(1) map lookup)
//   - При совпадении заменяет значение на "[REDACTED]"
//   - Не трогает атрибуты, не входящие в список
//
// Расширение: добавить ключ в sensitiveKeys — и он автоматически будет маскироваться
// во всех слоях (transport, usecase, repository).
//
// Важно: scrubber работает по имени ключа, а не по значению.
// Это означает, что поле "email" в любом контексте будет замаскировано.
// Для логирования email в аудит-целях используйте отдельный audit-логгер
// с записью в защищённое хранилище (не stdout).
type scrubHandler struct {
	inner slog.Handler
}

// sensitiveKeys — множество ключей атрибутов, которые НИКОГДА не пишутся в лог as-is.
// Нижний регистр: сравнение через strings.ToLower.
var sensitiveKeys = map[string]struct{}{
	"password":      {},
	"password_hash": {},
	"token":         {},
	"token_hash":    {},
	"authorization": {},
	"secret":        {},
	"api_key":       {},
	"access_token":  {},
	"refresh_token": {},
	"private_key":   {},
	"email":         {}, // PII — маскируем в обычных логах
	"phone":         {}, // PII
	"card_number":   {}, // PCI DSS
	"cvv":           {}, // PCI DSS
	"ssn":           {}, // PII
	"cookie":        {},
	"set-cookie":    {},
	"x-auth-token":  {},
	"x-api-key":     {},
}

const redacted = "[REDACTED]"

func newScrubHandler(inner slog.Handler) *scrubHandler {
	return &scrubHandler{inner: inner}
}

func (h *scrubHandler) Enabled(ctx context.Context, level slog.Level) bool {
	return h.inner.Enabled(ctx, level)
}

func (h *scrubHandler) Handle(ctx context.Context, r slog.Record) error {
	// Создаём новую запись, прогоняя каждый атрибут через scrubAttr.
	// Record.Clone() + AddAttrs — единственный безопасный способ модифицировать запись.
	clean := slog.NewRecord(r.Time, r.Level, r.Message, r.PC)
	r.Attrs(func(a slog.Attr) bool {
		clean.AddAttrs(scrubAttr(a))
		return true
	})
	return h.inner.Handle(ctx, clean)
}

func (h *scrubHandler) WithAttrs(attrs []slog.Attr) slog.Handler {
	cleaned := make([]slog.Attr, len(attrs))
	for i, a := range attrs {
		cleaned[i] = scrubAttr(a)
	}
	return &scrubHandler{inner: h.inner.WithAttrs(cleaned)}
}

func (h *scrubHandler) WithGroup(name string) slog.Handler {
	return &scrubHandler{inner: h.inner.WithGroup(name)}
}

// scrubAttr рекурсивно обходит атрибут (включая Group) и маскирует чувствительные поля.
func scrubAttr(a slog.Attr) slog.Attr {
	if _, sensitive := sensitiveKeys[strings.ToLower(a.Key)]; sensitive {
		return slog.String(a.Key, redacted)
	}
	// Рекурсивно обрабатываем Group-атрибуты (вложенные объекты).
	if a.Value.Kind() == slog.KindGroup {
		group := a.Value.Group()
		cleaned := make([]slog.Attr, len(group))
		for i, sub := range group {
			cleaned[i] = scrubAttr(sub)
		}
		return slog.Group(a.Key, attrsToAny(cleaned)...)
	}
	return a
}

func attrsToAny(attrs []slog.Attr) []any {
	out := make([]any, len(attrs))
	for i, a := range attrs {
		out[i] = a
	}
	return out
}
