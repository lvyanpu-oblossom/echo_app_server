package middleware

import (
	"net/http"
	"strings"

	"echo_app_golang/internal/config"
)

type ManageMiddleware struct{}

func NewManageMiddleware() *ManageMiddleware {
	return &ManageMiddleware{}
}

// Handle checks for API key in the header
func (m *ManageMiddleware) Handle(next http.HandlerFunc) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		// Get API key from header
		apiKey := r.Header.Get("X-API-Key")
		if apiKey == "" {
			// Try alternative header name
			apiKey = r.Header.Get("Authorization")
			if apiKey != "" {
				// Check if it's in format "Bearer <key>" or just the key
				if strings.HasPrefix(apiKey, "Bearer ") {
					apiKey = strings.TrimPrefix(apiKey, "Bearer ")
				}
			}
		}

		if config.GlobalConfig.APIKey == "" {
			http.Error(w, "Not support API key authentication", http.StatusUnauthorized)
			return
		}

		// Validate API key
		if apiKey == "" || apiKey != config.GlobalConfig.APIKey {
			http.Error(w, "Invalid or missing API key", http.StatusUnauthorized)
			return
		}

		// API key is valid, continue to next handler
		next(w, r)
	}
}
