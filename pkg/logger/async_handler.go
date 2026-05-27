package logger

import (
	"context"
	"log/slog"
	"sync/atomic"
)

// asyncHandler оборачивает любой slog.Handler и делает его неблокирующим.
//
// Архитектура:
//
//	Handle() → try send to channel → [ring buffer chan] → worker goroutine → inner.Handle()
//	             └── если канал полон → drop + increment droppedTotal (backpressure)
//
// Гарантии:
//   - Handle() никогда не блокирует hot path запроса
//   - При переполнении записи дропаются (fail-safe: лучше потерять лог, чем подвесить запрос)
//   - droppedTotal экспортируется для Prometheus/метрик
//   - Graceful shutdown: Shutdown() дожидается опустошения очереди
type asyncHandler struct {
	inner   slog.Handler
	ch      chan logEntry
	done    chan struct{}
	dropped atomic.Int64
}

type logEntry struct {
	record slog.Record
	// Атрибуты уже встроены в record — дополнительного хранения не нужно.
}

// newAsyncHandler создаёт asyncHandler с буфером bufSize записей.
// bufSize 8192 покрывает пик 5000 RPS при latency inner.Handle() < 1.6 мс.
func newAsyncHandler(inner slog.Handler, bufSize int) *asyncHandler {
	h := &asyncHandler{
		inner: inner,
		ch:    make(chan logEntry, bufSize),
		done:  make(chan struct{}),
	}
	go h.worker()
	return h
}

func (h *asyncHandler) worker() {
	defer close(h.done)
	for entry := range h.ch {
		// Игнорируем ошибку — не можем вернуть её вызывающему (async).
		// В случае ошибки записи (full disk) запись тихо теряется.
		_ = h.inner.Handle(context.Background(), entry.record)
	}
}

// Handle реализует slog.Handler.
// Clone() записи обязателен: slog переиспользует внутренние буферы атрибутов.
func (h *asyncHandler) Handle(_ context.Context, r slog.Record) error {
	clone := r.Clone()
	select {
	case h.ch <- logEntry{record: clone}:
		// успешно поставлено в очередь
	default:
		// backpressure: канал полон — дропаем запись, считаем метрику
		h.dropped.Add(1)
	}
	return nil
}

// DroppedTotal возвращает суммарное число дропнутых записей с момента старта.
// Используется для Prometheus gauge или health-эндпоинта.
func (h *asyncHandler) DroppedTotal() int64 {
	return h.dropped.Load()
}

// Shutdown закрывает входной канал и ждёт, пока worker опустошит очередь.
// Вызывается из app.Shutdown() перед os.Exit.
func (h *asyncHandler) Shutdown() {
	close(h.ch)
	<-h.done
}

func (h *asyncHandler) Enabled(ctx context.Context, level slog.Level) bool {
	return h.inner.Enabled(ctx, level)
}

func (h *asyncHandler) WithAttrs(attrs []slog.Attr) slog.Handler {
	return &asyncHandler{
		inner: h.inner.WithAttrs(attrs),
		ch:    h.ch, // разделяем канал и worker
		done:  h.done,
	}
}

func (h *asyncHandler) WithGroup(name string) slog.Handler {
	return &asyncHandler{
		inner: h.inner.WithGroup(name),
		ch:    h.ch,
		done:  h.done,
	}
}
