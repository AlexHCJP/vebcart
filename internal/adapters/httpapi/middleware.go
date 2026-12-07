package httpapi

import (
	"context"
	"fmt"
	"log/slog"
	"net/http"
	"vebinar22/internal/domain"
)

func LogMiddleware(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		slog.Info("HTTP", "Method", r.Method, "URL", r.URL.Path)
		next.ServeHTTP(w, r)
	})
}
func authMiddleware(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		token := r.Header.Get("Authorization")

		parseToken, err := domain.ParseToken(token)
		if err != nil || !parseToken.Valid {
			fmt.Println(err)
			w.WriteHeader(http.StatusUnauthorized)
			return
		}

		claims := parseToken.Claims.(*domain.CustomClaimsExample)
		userId := claims.UserId
		slog.Info("user_id", userId)
		next.ServeHTTP(w, r.WithContext(context.WithValue(r.Context(), "id", userId)))
	})
}

func getAuth(ctx context.Context) (int, error) {
	value, ok := ctx.Value("id").(int)
	if !ok {
		return 0, fmt.Errorf("Токен Жок")
	}
	return value, nil
}
