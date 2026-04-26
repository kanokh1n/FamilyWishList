package middleware

import (
	"FamilyWishList/internal/token"
	"context"
	"net/http"
	"strings"
)

func Auth(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		var jwtToken string

		jwtToken = r.Header.Get("Authorization")
		jwtToken = strings.TrimPrefix(jwtToken, "Bearer ")
		if jwtToken == "" {
			w.WriteHeader(http.StatusUnauthorized)
			return
		}

		userId, err := token.ParseToken(jwtToken)
		ctx := context.WithValue(r.Context(), "user_id", userId)
		if err != nil {
			w.WriteHeader(http.StatusBadRequest)
			return
		}
		next.ServeHTTP(w, r.WithContext(ctx))
	})
}
