package transport

import (
	"log/slog"
	"net/http"

	"github.com/go-chi/chi/v5"
	"github.com/go-chi/chi/v5/middleware"
)

func NewRouter(log *slog.Logger, h *Handlers) *chi.Mux {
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
		r.Get("/currencies", h.Currencies)
		r.Post("/register", h.Register)
		r.Route("/users/{userID}", func(r chi.Router) {
			r.Post("/wishes", h.AddWish)
			r.Post("/expenses", h.AddExpense)
			r.Get("/wishes", h.ListWishes)
			r.Get("/expenses", h.ListExpenses)
			r.Get("/calculate", h.Calculate)
		})
	})

	mountWebUI(r)

	return r
}
