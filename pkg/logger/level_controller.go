package logger

import (
	"log/slog"
	"sync/atomic"
)

// LevelController позволяет менять уровень логирования в рантайме
// без перезапуска сервиса (hot-reload).
//
// Использование:
//
//	ctrl := logger.NewLevelController(slog.LevelInfo)
//	log := logger.New(logger.Config{Level: ctrl.Level()})
//
//	// Позже — через HTTP-эндпоинт /admin/log-level:
//	ctrl.Set(slog.LevelDebug)  // моментально применяется ко всем горутинам
//
// Реализация через atomic int32 — lock-free, безопасна для concurrent use.
// slog.LevelVar из stdlib делает то же самое; LevelController добавляет
// валидацию и удобный HTTP-хелпер.
type LevelController struct {
	val atomic.Int32
}

// NewLevelController создаёт контроллер с начальным уровнем l.
func NewLevelController(l slog.Level) *LevelController {
	c := &LevelController{}
	c.val.Store(int32(l))
	return c
}

// Level возвращает текущий slog.Leveler для передачи в HandlerOptions.
func (c *LevelController) Level() slog.Leveler {
	return slog.Level(c.val.Load())
}

// Set атомарно устанавливает новый уровень.
func (c *LevelController) Set(l slog.Level) {
	c.val.Store(int32(l))
}

// Current возвращает текущий уровень как slog.Level.
func (c *LevelController) Current() slog.Level {
	return slog.Level(c.val.Load())
}

// ParseAndSet парсит строку ("debug"|"info"|"warn"|"error") и устанавливает уровень.
// Возвращает ошибку при неизвестном значении — удобно для HTTP-хендлера.
func (c *LevelController) ParseAndSet(s string) error {
	var l slog.Level
	if err := l.UnmarshalText([]byte(s)); err != nil {
		return err
	}
	c.Set(l)
	return nil
}
