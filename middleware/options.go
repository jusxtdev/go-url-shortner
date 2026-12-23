package middleware

import (
	"log/slog"
	"net/http"
)

// a middleware that sends an OPTIONS response for preflight requests

func OptionsMiddleware(next *http.ServeMux, allowedOrigins []string) http.Handler {
	allowed := make(map[string]int, len(allowedOrigins))
	for _, origin := range allowedOrigins {
		if origin != "" {
			allowed[origin] = 1
		}
	}
	slog.Debug("OptionsMiddleware initialized", "allowedOrigins", allowedOrigins)

	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		origin := r.Header.Get("Origin")
		if _, ok := allowed[origin]; ok {
			w.Header().Set("Access-Control-Allow-Origin", origin)
			w.Header().Set("Access-Control-Allow-Methods", "GET, POST, PUT, DELETE, OPTIONS")
			w.Header().Set("Access-Control-Allow-Headers", "Content-Type, Authorization")
		}

		if r.Method == http.MethodOptions {
			w.WriteHeader(http.StatusOK)
			return
		}

		next.ServeHTTP(w, r)
	})
}
