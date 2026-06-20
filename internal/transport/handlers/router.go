package handlers

import (
	"context"
	"net/http"
	"sync"
	"time"

	"github.com/go-chi/chi/v5"
	"github.com/go-chi/chi/v5/middleware"
	"mogu_pozvolit/internal/transport"
)

// NewRouter wires all routes and middleware.
// ctx is forwarded to rateLimiter so its background cleanup goroutine
// stops cleanly when the application shuts down.
func NewRouter(ctx context.Context, h *Handlers, auth TokenValidator) *chi.Mux {
	r := chi.NewRouter()

	r.Use(middleware.RequestID)
	//r.Use(middleware.RealIP)
	r.Use(middleware.Recoverer)
	r.Use(middleware.Logger)
	r.Use(securityHeaders)

	r.Get("/health", func(w http.ResponseWriter, _ *http.Request) {
		w.WriteHeader(http.StatusOK)
		_, _ = w.Write([]byte("ok"))
	})

	r.Route("/api", func(r chi.Router) {
		// ── Public endpoints (rate-limited) ───────────────────────────────────
		r.With(rateLimiter(ctx, 10, time.Minute)).Post("/register", h.Users.Register)
		r.With(rateLimiter(ctx, 10, time.Minute)).Post("/login", h.Auth.Login)

		// Password reset is public and rate-limited to 5 req/min per IP to
		// limit brute-force attempts against the endpoint.
		r.With(rateLimiter(ctx, 5, time.Minute)).Post("/password/reset", h.Users.ResetPassword)

		r.Get("/currencies", h.Items.Currencies)

		// ── Authenticated endpoints ───────────────────────────────────────────
		r.Group(func(r chi.Router) {
			r.Use(AuthMiddleware(auth))

			r.Post("/logout", h.Auth.Logout)
			r.Post("/wishes/import", h.Items.ImportWish)

			r.Route("/users/{userID}", func(r chi.Router) {
				r.Use(OwnershipMiddleware)

				r.Get("/", h.Users.GetProfile)
				r.Patch("/", h.Users.UpdateProfile)

				// Password change requires auth + ownership — same as other user routes.
				r.Patch("/password", h.Users.ChangePassword)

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

// securityHeaders adds a basic set of HTTP security headers to every response.
func securityHeaders(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("X-Content-Type-Options", "nosniff")
		w.Header().Set("X-Frame-Options", "DENY")
		w.Header().Set("Referrer-Policy", "strict-origin-when-cross-origin")
		w.Header().Set("Content-Security-Policy",
			"default-src 'self'; base-uri 'self'; frame-ancestors 'none'; object-src 'none'; "+
				"script-src 'self'; style-src 'self' 'unsafe-inline'; img-src 'self' data:; font-src 'self'; "+
				"connect-src 'self'; form-action 'self'")

		next.ServeHTTP(w, r)
	})
}

// rateLimiter is a simple in-memory per-IP limiter.
// max — maximum requests per window.
// Used only for public endpoints (/login, /register, /password/reset).
//
// For a multi-replica production deployment, replace with a Redis-backed solution.
//
// The background cleanup goroutine respects ctx: it exits when the server shuts
// down, avoiding the goroutine leak that time.Tick caused previously.
func rateLimiter(ctx context.Context, max int, window time.Duration) func(http.Handler) http.Handler {
	type entry struct {
		count   int
		resetAt time.Time
	}

	var (
		mu      sync.Mutex
		buckets = make(map[string]*entry)
	)

	ticker := time.NewTicker(window)
	go func() {
		defer ticker.Stop()
		for {
			select {
			case <-ctx.Done():
				return
			case <-ticker.C:
				mu.Lock()
				now := time.Now()
				for ip, e := range buckets {
					if now.After(e.resetAt) {
						delete(buckets, ip)
					}
				}
				mu.Unlock()
			}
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
