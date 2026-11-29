package middleware

import (
	u "binance/internal/utils"
	"net/http"
	"strings"
)

func AuthMiddleware(storedHash string) func(http.Handler) http.Handler {
	return func(next http.Handler) http.Handler {
		return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			authHeader := r.Header.Get("Authorization")
			if authHeader == "" {
				u.WriteError(w, http.StatusUnauthorized, "missing authorization header")
				return
			}

			parts := strings.Fields(authHeader)
			if len(parts) != 2 || parts[0] != "Bearer" {
				u.WriteError(w, http.StatusUnauthorized, "invalid authorization header")
				return
			}

			token := parts[1]
			if err := ValidateToken(token, storedHash); !err {
				u.WriteError(w, http.StatusUnauthorized, "invalid token")
				return
			}

			next.ServeHTTP(w, r)
		})
	}
}
