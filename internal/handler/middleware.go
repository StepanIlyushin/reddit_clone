package handler

import (
	"context"
	"net/http"
	"strings"

	"github.com/golang-jwt/jwt/v5"
)

type contextKey string

const userContextKey contextKey = "user"

func AuthMiddleware(next http.HandlerFunc) http.HandlerFunc {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		authHeader := r.Header.Get("Authorization")
		if authHeader == "" {
			writeJSON(w, http.StatusUnauthorized, map[string]string{
				"message": "missing authorization header",
			})
			return
		}

		tokenString, found := strings.CutPrefix(authHeader, "Bearer ")
		if !found || tokenString == "" {
			writeJSON(w, http.StatusUnauthorized, map[string]string{
				"message": "invalid authorization format",
			})
			return
		}

		claims := &SessionClaims{}
		_, err := jwt.ParseWithClaims(tokenString, claims, func(token *jwt.Token) (any, error) {
			if token.Method != jwt.SigningMethodHS256 {
				return nil, jwt.ErrSignatureInvalid
			}
			return jwtSecret, nil
		})

		if err != nil {
			writeJSON(w, http.StatusUnauthorized, map[string]string{
				"message": "invalid or expired token",
			})
			return
		}

		ctx := context.WithValue(r.Context(), userContextKey, claims.User)
		next.ServeHTTP(w, r.WithContext(ctx))
	})
}
