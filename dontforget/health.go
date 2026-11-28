package dontforget

import (
	"net/http"

	"github.com/go-chi/chi/v5"
)

// NewHandler serves the consumer's health endpoint, GET /DontForget/health, with chi.
func NewHandler() http.Handler {
	router := chi.NewRouter()
	router.Get("/DontForget/health", func(w http.ResponseWriter, _ *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		w.WriteHeader(http.StatusOK)
		_, _ = w.Write([]byte(`{"status":"ok"}`))
	})
	return router
}
