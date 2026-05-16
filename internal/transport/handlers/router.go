package handlers

import (
	"net/http"
	"sync"
	"time"

	"github.com/go-chi/chi/v5"
	"github.com/go-chi/chi/v5/middleware"
	"mogu_pozvolit/internal/transport"
)

// NewRouter монтирует все маршруты и middleware.
// auth инжектируется как интерфейс — transport не зависит от конкретного пакета usecase.
func NewRouter(h *Handlers, auth TokenValidator) *chi.Mux {
	r := chi.NewRouter()

	r.Use(middleware.RequestID)
	r.Use(middleware.RealIP)
	r.Use(middleware.Recoverer)
	r.Use(middleware.Logger)
	r.Use(securityHeaders)

	r.Get("/health", func(w http.ResponseWriter, _ *http.Request) {
		w.WriteHeader(http.StatusOK)
		_, _ = w.Write([]byte("ok"))
	})

	r.Route("/api", func(r chi.Router) {
		// Публичные эндпоинты с rate limiting — защита от брутфорса.
		r.With(rateLimiter(10, time.Minute)).Post("/register", h.Users.Register)
		r.With(rateLimiter(10, time.Minute)).Post("/login", h.Auth.Login)

		r.Get("/currencies", h.Items.Currencies)

		r.Group(func(r chi.Router) {
			r.Use(AuthMiddleware(auth))

			r.Post("/logout", h.Auth.Logout)

			r.Route("/users/{userID}", func(r chi.Router) {
				r.Use(OwnershipMiddleware)

				r.Get("/", h.Users.GetProfile)
				r.Patch("/", h.Users.UpdateProfile)

				r.Post("/wishes", h.Items.AddWish)
				r.Get("/wishes", h.Items.ListWishes)
				r.Delete("/wishes/{itemID}", h.Items.DeleteWish)

				r.Post("/expenses", h.Items.AddExpense)
				r.Get("/expenses", h.Items.ListExpenses)
				r.Delete("/expenses/{itemID}", h.Items.DeleteExpense)

				r.Get("/calculate", h.Items.Calculate)
			})
		})
	})

	transport.MountWebUI(r)

	return r
}

// securityHeaders выставляет базовые HTTP security headers на каждый ответ.
func securityHeaders(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("X-Content-Type-Options", "nosniff")
		w.Header().Set("X-Frame-Options", "DENY")
		w.Header().Set("Referrer-Policy", "strict-origin-when-cross-origin")
		w.Header().Set("Content-Security-Policy",
			"default-src 'self'; script-src 'self'; style-src 'self' 'unsafe-inline'")
		next.ServeHTTP(w, r)
	})
}

// rateLimiter — простой in-memory per-IP лимитер.
// max — максимум запросов за window.
// Используется только для публичных эндпоинтов (/login, /register).
//
// Для продакшена с несколькими репликами заменить на Redis-based решение.
func rateLimiter(max int, window time.Duration) func(http.Handler) http.Handler {
	type entry struct {
		count   int
		resetAt time.Time
	}

	var (
		mu      sync.Mutex
		buckets = make(map[string]*entry)
	)

	// Фоновая очистка устаревших бакетов раз в window.
	go func() {
		for range time.Tick(window) {
			mu.Lock()
			now := time.Now()
			for ip, e := range buckets {
				if now.After(e.resetAt) {
					delete(buckets, ip)
				}
			}
			mu.Unlock()
		}
	}()

	return func(next http.Handler) http.Handler {
		return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			ip := r.RemoteAddr

			mu.Lock()
			e, ok := buckets[ip]
			if !ok || time.Now().After(e.resetAt) {
				e = &entry{count: 0, resetAt: time.Now().Add(window)}
				buckets[ip] = e
			}
			e.count++
			count := e.count
			mu.Unlock()

			if count > max {
				w.Header().Set("Retry-After", window.String())
				JsonError(w, http.StatusTooManyRequests, "too many requests")
				return
			}

			next.ServeHTTP(w, r)
		})
	}
}
