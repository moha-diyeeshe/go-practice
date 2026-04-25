package http

import (
	"encoding/json"
	"net/http"
)

func healthHandler(dbChecker func() error) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		if err := dbChecker(); err != nil {
			w.Header().Set("Content-Type", "application/json")
			w.WriteHeader(http.StatusServiceUnavailable)
			_ = json.NewEncoder(w).Encode(map[string]string{
				"status": "down",
				"db":     "unreachable",
				"error":  err.Error(),
			})
			return
		}

		w.Header().Set("Content-Type", "application/json")
		w.WriteHeader(http.StatusOK)
		_ = json.NewEncoder(w).Encode(map[string]string{
			"status": "ok",
			"db":     "healthy",
		})
	}
}