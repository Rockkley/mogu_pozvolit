package handlers

import (
	"mogu_pozvolit/internal/transport"
	"net/http"

	"github.com/go-chi/chi/v5"
	"github.com/go-chi/chi/v5/middleware"
)

// NewRouter wires all routes and middleware.
// auth is injected so AuthMiddleware depends on an interface, not a concrete type.
func NewRouter(h *Handlers, auth TokenValidator) *chi.Mux {
	r := chi.NewRouter()

	r.Use(middleware.RequestID)
	r.Use(middleware.RealIP)
	r.Use(middleware.Recoverer)
	r.Use(middleware.Logger)

	r.Get("/health", func(w http.ResponseWriter, _ *http.Request) {
		w.WriteHeader(http.StatusOK)
		_, _ = w.Write([]byte("ok"))
	})

	r.Route("/api", func(r chi.Router) {
		// Public endpoints — no auth required.
		r.Post("/register", h.Users.Register)
		r.Post("/login", h.Auth.Login)

		r.Get("/currencies", h.Items.Currencies)

		// Protected endpoints.
		r.Group(func(r chi.Router) {
			r.Use(AuthMiddleware(auth))

			// Logout: token comes from Authorization header, no URL param needed.
			r.Post("/logout", h.Auth.Logout)

			// User-scoped resources: OwnershipMiddleware compares
			// the token's userID against the {userID} URL parameter.
			r.Route("/users/{userID}", func(r chi.Router) {
				r.Use(OwnershipMiddleware)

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
