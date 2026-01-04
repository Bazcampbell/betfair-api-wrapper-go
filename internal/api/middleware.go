// internal/api/handlers/middleware.go

package api

import (
	"betfair-api-wrapper-go/internal/util"
	"net/http"
	"strings"

	"github.com/gorilla/mux"
)

// Middleware to verify API key
func (s *APIServer) AuthMiddlewareMux() mux.MiddlewareFunc {
	return func(next http.Handler) http.Handler {
		return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			apiKey := r.Header.Get("X-API-Key")
			if apiKey == "" {
				util.RespondJSON(w, map[string]string{"message": "missing X-API-Key"}, http.StatusUnauthorized)
				return
			}
			if !strings.EqualFold(apiKey, s.apiKey) {
				util.RespondJSON(w, map[string]string{"message": "invalid API key"}, http.StatusForbidden)
				return
			}
			next.ServeHTTP(w, r)
		})
	}
}

func (s *APIServer) CorsMiddlewareMux() mux.MiddlewareFunc {
	return func(next http.Handler) http.Handler {
		return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			w.Header().Set("Access-Control-Allow-Origin", "*")
			w.Header().Set("Access-Control-Allow-Methods", "GET, POST, OPTIONS")
			w.Header().Set("Access-Control-Allow-Headers", "Content-Type, X-API-Key")

			if r.Method == http.MethodOptions {
				w.WriteHeader(http.StatusOK)
				return
			}

			next.ServeHTTP(w, r)
		})
	}
}
