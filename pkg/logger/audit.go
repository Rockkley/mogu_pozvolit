package logger

import (
	"context"
	"log/slog"
	"os"
)

// AuditLogger пишет события безопасности в отдельный поток.
//
// Отличия от основного логгера:
//   - НЕ применяет scrubber к email/token — аудит требует реальных данных
//   - Пишет синхронно (важно: аудит не должен теряться при drop)
//   - Отдельный файл или отдельный Loki-stream с меткой log_type=audit
//   - Хранится дольше (90 дней vs 30 дней для обычных логов)
//
// Категории аудит-событий:
//
//	auth.login.success   — успешный вход
//	auth.login.failure   — неверные credentials
//	auth.logout          — выход
//	user.register        — регистрация
//	user.delete          — удаление аккаунта
//	item.add             — добавление желания/расхода
//	item.delete          — удаление
//	rate_limit.triggered — срабатывание rate limiter
type AuditLogger struct {
	log *slog.Logger
}

// NewAuditLogger создаёт аудит-логгер.
// output: отдельный файл или os.Stdout с меткой (Promtail разделит по метке).
func NewAuditLogger(output *os.File) *AuditLogger {
	if output == nil {
		output = os.Stdout
	}
	// Синхронный JSONHandler — аудит не дропается.
	// addSource=false: в аудите важен кто и что, не где в коде.
	h := slog.NewJSONHandler(output, &slog.HandlerOptions{
		Level: slog.LevelInfo,
		ReplaceAttr: func(_ []string, a slog.Attr) slog.Attr {
			if a.Key == slog.TimeKey {
				a.Key = "ts"
			}
			return a
		},
	})
	return &AuditLogger{
		log: slog.New(h).With(slog.String("log_type", "audit")),
	}
}

// Event логирует аудит-событие.
//
// Пример:
//
//	audit.Event(ctx, "auth.login.success", slog.String("user_id", id.String()))
func (a *AuditLogger) Event(ctx context.Context, event string, attrs ...any) {
	reqID := ""
	if l, ok := ctx.Value(ctxKey{}).(*slog.Logger); ok && l != nil {
		// Извлекаем request_id из контекстного логгера через Handler.
		// Упрощённый подход: передаём как атрибут явно.
		_ = l
	}

	allAttrs := make([]any, 0, len(attrs)+2)
	allAttrs = append(allAttrs, slog.String("event", event))
	if reqID != "" {
		allAttrs = append(allAttrs, slog.String("request_id", reqID))
	}
	allAttrs = append(allAttrs, attrs...)

	a.log.InfoContext(ctx, "audit", allAttrs...)
}

// LoginSuccess логирует успешную аутентификацию.
func (a *AuditLogger) LoginSuccess(ctx context.Context, userID, requestID string) {
	a.log.InfoContext(ctx, "audit",
		slog.String("event", "auth.login.success"),
		slog.String("user_id", userID),
		slog.String("request_id", requestID),
	)
}

// LoginFailure логирует неудачную попытку входа.
// email логируется для выявления brute-force по конкретному аккаунту.
func (a *AuditLogger) LoginFailure(ctx context.Context, email, requestID, reason string) {
	a.log.WarnContext(ctx, "audit",
		slog.String("event", "auth.login.failure"),
		slog.String("email", email), // в аудите email допустим
		slog.String("request_id", requestID),
		slog.String("reason", reason),
	)
}

// RateLimitTriggered логирует срабатывание rate limiter.
func (a *AuditLogger) RateLimitTriggered(ctx context.Context, ip, path, requestID string) {
	a.log.WarnContext(ctx, "audit",
		slog.String("event", "rate_limit.triggered"),
		slog.String("ip", ip),
		slog.String("path", path),
		slog.String("request_id", requestID),
	)
}
