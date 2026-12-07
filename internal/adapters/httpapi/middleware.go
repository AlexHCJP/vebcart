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

type PermissionMiddleware struct {
	next      http.Handler
	typeUsers []string
}

func NewPermissionMiddleware(next http.Handler, typeUsers []string) *PermissionMiddleware {
	return &PermissionMiddleware{
		next:      next,
		typeUsers: typeUsers,
	}
}

func WithPermissionMiddleware(typeUsers []string) func(http.Handler) http.Handler {
	return func(next http.Handler) http.Handler {
		return NewPermissionMiddleware(next, typeUsers)
	}
}

func (p PermissionMiddleware) ServeHTTP(writer http.ResponseWriter, request *http.Request) {
	typeUser := request.Header.Get("type")
	for _, t := range p.typeUsers {
		if t == typeUser {
			p.next.ServeHTTP(writer, request)
			return
		}
	}
	writer.WriteHeader(http.StatusForbidden)
	fmt.Fprint(writer, "Forbidden")
}

// Chain применяет middleware к обработчику. Первый в списке - внешний:
// Chain(h, A, B) == A(B(h)), запрос проходит A -> B -> h.
func Chain(h http.Handler, mws ...func(http.Handler) http.Handler) http.Handler {
	for i := len(mws) - 1; i >= 0; i-- {
		h = mws[i](h)
	}
	return h
}
