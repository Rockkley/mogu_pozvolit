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
	r.Use(middleware.Recoverer)
	r.Use(middleware.Logger)
	r.Use(securityHeaders)

	r.Get("/health", func(w http.ResponseWriter, _ *http.Request) {
		w.WriteHeader(http.StatusOK)
		_, _ = w.Write([]byte("ok"))
	})

	r.Route("/api", func(r chi.Router) {
		// ── Public: no auth required ──────────────────────────────────────────

		// App config — returns non-secret config (e.g. Telegram bot username).
		r.Get("/config", h.AppConfig)

		// Standard email+password auth
		r.With(rateLimiter(ctx, 10, time.Minute)).Post("/register", h.Users.Register)
		r.With(rateLimiter(ctx, 10, time.Minute)).Post("/login", h.Auth.Login)

		// Password reset is public and rate-limited to 5 req/min per IP to
		// limit brute-force attempts against the endpoint.
		r.With(rateLimiter(ctx, 5, time.Minute)).Post("/password/reset", h.Users.ResetPassword)

		// Telegram Login Widget auth (login or auto-register).
		// Rate-limited to match /login.
		r.With(rateLimiter(ctx, 10, time.Minute)).Post("/auth/telegram", h.Auth.TelegramLogin)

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

				r.Patch("/password", h.Users.ChangePassword)

				// Telegram account linking / unlinking
				r.Post("/telegram", h.Auth.LinkTelegram)
				r.Delete("/telegram", h.Auth.UnlinkTelegram)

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
//
// CSP notes for the Telegram Login Widget (https://telegram.org/js/telegram-widget.js):
//   - script-src includes https://telegram.org for the external widget script itself.
//   - 'unsafe-eval' is required because telegram-widget.js internally calls eval()
//     (via its own __parseFunction/initWidget) to turn the string
//     data-onauth="__tgAuthCallback(user)" into a callable function reference.
//     This is an implementation detail of Telegram's script, not something this
//     app's own code does. There is no CSP mechanism to scope 'unsafe-eval' to a
//     single script origin — it applies to the whole script-src allowlist
//     ('self' + telegram.org here). The alternative that avoids 'unsafe-eval'
//     entirely is switching to Telegram's JS SDK (Telegram.Login.auth(options,
//     callback)) with a real function reference instead of the data-onauth string,
//     which trades the auto-rendered iframe button for a manually built one.
//   - The sha256 hash allowlists the small inline <script> the widget injects to
//     wire up the callback stub; still required independently of 'unsafe-eval'.
//   - frame-src includes https://oauth.telegram.org because the widget renders its
//     login button inside an iframe served from that origin.
//   - img-src includes https://t.me and https://*.telegram.org for user avatars
//     returned in photo_url (when data-userpic is not disabled).
func securityHeaders(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("X-Content-Type-Options", "nosniff")
		w.Header().Set("X-Frame-Options", "SAMEORIGIN")
		w.Header().Set("Referrer-Policy", "strict-origin-when-cross-origin")
		w.Header().Set("Content-Security-Policy",
			"default-src 'self'; "+
				"base-uri 'self'; "+
				"frame-ancestors 'self'; "+
				"frame-src https://oauth.telegram.org; "+
				"object-src 'none'; "+
				// 'unsafe-eval': telegram-widget.js parses data-onauth via eval() internally.
				// 'sha256-...': hash of the inline callback-stub script the widget injects.
				"script-src 'self' https://telegram.org 'unsafe-eval' 'sha256-ieoeWczDHkReVBsRBqaal5AFMlBtNjMzgwKvLqi/tSU='; "+
				"style-src 'self' 'unsafe-inline'; "+
				"img-src 'self' data: https://t.me https://*.telegram.org; "+
				"font-src 'self'; "+
				"connect-src 'self'; "+
				"form-action 'self'")

		next.ServeHTTP(w, r)
	})
}

// rateLimiter is a simple in-memory per-IP limiter.
// max — maximum requests per window.
// Used only for public endpoints (/login, /register, /password/reset, /auth/telegram).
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
