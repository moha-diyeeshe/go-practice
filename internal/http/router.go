package http

import (
	"net/http"
	"github.com/go-chi/chi/v5"
)
func NewRouter(dbChecker func() error) http.Handler {
	r := chi.NewRouter()
	r.Get("/health", healthHandler(dbChecker))
	// Add more routes here as needed, e.g.:
	// r.Get("/users", usersHandler)
	// r.Post("/login", loginHandler)
	return r
}