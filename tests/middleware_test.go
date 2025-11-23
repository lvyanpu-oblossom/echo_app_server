package ai

import (
	"net/http"
	"net/http/httptest"
	"testing"

	"echo_app_golang/internal/config"
	"echo_app_golang/internal/middleware"
)

func TestManageMiddleware(t *testing.T) {
	// Set up test config
	config.GlobalConfig = &config.Config{
		APIKey: "test_api_key_123",
	}

	middleware := middleware.NewManageMiddleware()

	tests := []struct {
		name           string
		apiKey         string
		headerName     string
		expectedStatus int
	}{
		{
			name:           "Valid API key in X-API-Key header",
			apiKey:         "test_api_key_123",
			headerName:     "X-API-Key",
			expectedStatus: http.StatusOK,
		},
		{
			name:           "Valid API key in Authorization header",
			apiKey:         "test_api_key_123",
			headerName:     "Authorization",
			expectedStatus: http.StatusOK,
		},
		{
			name:           "Valid API key in Authorization header with Bearer prefix",
			apiKey:         "Bearer test_api_key_123",
			headerName:     "Authorization",
			expectedStatus: http.StatusOK,
		},
		{
			name:           "Invalid API key",
			apiKey:         "wrong_key",
			headerName:     "X-API-Key",
			expectedStatus: http.StatusUnauthorized,
		},
		{
			name:           "Missing API key",
			apiKey:         "",
			headerName:     "X-API-Key",
			expectedStatus: http.StatusUnauthorized,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			req, err := http.NewRequest("GET", "/test", nil)
			if err != nil {
				t.Fatal(err)
			}

			if tt.apiKey != "" {
				req.Header.Set(tt.headerName, tt.apiKey)
			}

			rr := httptest.NewRecorder()
			called := false

			handler := middleware.Handle(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
				called = true
				w.WriteHeader(http.StatusOK)
			}))

			handler.ServeHTTP(rr, req)

			if rr.Code != tt.expectedStatus {
				t.Errorf("handler returned wrong status code: got %v want %v", rr.Code, tt.expectedStatus)
			}

			if tt.expectedStatus == http.StatusOK && !called {
				t.Error("handler was not called when it should have been")
			}

			if tt.expectedStatus == http.StatusUnauthorized && called {
				t.Error("handler was called when it should not have been")
			}
		})
	}
}
