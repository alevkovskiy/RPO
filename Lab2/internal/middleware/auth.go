package middleware

import (
	"context"
	"encoding/json"
	"net/http"
	"strings"

	"lab2/internal/service"
)

type contextKey string

const claimsContextKey contextKey = "auth_claims"

// AuthMiddleware проверяет JWT в заголовке Authorization: Bearer <token>.
type AuthMiddleware struct {
	auth *service.AuthService
}

func NewAuthMiddleware(auth *service.AuthService) *AuthMiddleware {
	return &AuthMiddleware{auth: auth}
}

func (m *AuthMiddleware) RequireAuth(next http.HandlerFunc) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		token := extractBearerToken(r.Header.Get("Authorization"))
		if token == "" {
			writeUnauthorized(w, "требуется авторизация")
			return
		}

		claims, err := m.auth.ParseToken(token)
		if err != nil {
			writeUnauthorized(w, "неверный или просроченный токен")
			return
		}

		ctx := context.WithValue(r.Context(), claimsContextKey, claims)
		next.ServeHTTP(w, r.WithContext(ctx))
	}
}

func ClaimsFromContext(ctx context.Context) *service.AuthClaims {
	claims, ok := ctx.Value(claimsContextKey).(*service.AuthClaims)
	if !ok {
		return nil
	}

	return claims
}

func extractBearerToken(header string) string {
	if !strings.HasPrefix(header, "Bearer ") {
		return ""
	}

	return strings.TrimSpace(strings.TrimPrefix(header, "Bearer "))
}

func writeUnauthorized(w http.ResponseWriter, message string) {
	w.Header().Set("Content-Type", "application/json; charset=utf-8")
	w.WriteHeader(http.StatusUnauthorized)
	_ = json.NewEncoder(w).Encode(map[string]string{"error": message})
}
