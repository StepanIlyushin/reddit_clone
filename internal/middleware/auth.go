package middleware

import (
	"context"
	"net/http"
	"redditclone/internal/httputil"
	"redditclone/internal/user"
	"strings"

	"github.com/golang-jwt/jwt/v5"
)

type contextKey string

const UserContextKey contextKey = "user"

func AuthMiddleware(jwtSecret []byte, next http.HandlerFunc) http.HandlerFunc {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		authHeader := r.Header.Get("Authorization")
		if authHeader == "" {
			httputil.WriteJSON(w, http.StatusUnauthorized, map[string]string{
				"message": "missing authorization header",
			})
			return
		}

		tokenString, found := strings.CutPrefix(authHeader, "Bearer ")
		if !found || tokenString == "" {
			httputil.WriteJSON(w, http.StatusUnauthorized, map[string]string{
				"message": "invalid authorization format",
			})
			return
		}

		claims := &user.SessionClaims{}
		_, err := jwt.ParseWithClaims(tokenString, claims, func(token *jwt.Token) (any, error) {
			if token.Method != jwt.SigningMethodHS256 {
				return nil, jwt.ErrSignatureInvalid
			}
			return jwtSecret, nil
		})

		if err != nil {
			httputil.WriteJSON(w, http.StatusUnauthorized, map[string]string{
				"message": "invalid or expired token",
			})
			return
		}

		ctx := context.WithValue(r.Context(), UserContextKey, claims.User)
		next.ServeHTTP(w, r.WithContext(ctx))
	})
}
