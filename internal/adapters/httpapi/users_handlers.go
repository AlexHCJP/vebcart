package httpapi

import (
	"encoding/json"
	"log/slog"
	"net/http"
	"vebinar22/internal/ports"
)

type UserHandlers struct {
	userSrv ports.UserService
}

func NewUserHandler(userSrv ports.UserService) *UserHandlers {
	return &UserHandlers{
		userSrv: userSrv,
	}
}

func (handler *UserHandlers) Register(mux *http.ServeMux) {
	//mux.Handle("GET /profile", NewPermissionMiddleware(authMiddleware(http.HandlerFunc(handler.profile)), []string{"admin"}))
	//mux.Handle("GET /profile", authMiddleware(NewPermissionMiddleware(http.HandlerFunc(handler.profile), []string{"admin"})))
	mux.Handle("GET /profile", Chain(http.HandlerFunc(handler.profile), authMiddleware, WithPermissionMiddleware([]string{"admin"})))

}

func (handler *UserHandlers) profile(w http.ResponseWriter, r *http.Request) {
	userId, err := getAuth(r.Context())
	if err != nil {

		w.WriteHeader(http.StatusBadRequest)
		return
	}

	profile, err := handler.userSrv.Profile(userId)
	if err != nil {
		slog.Info("data service", err)

		w.WriteHeader(http.StatusBadRequest)
		return
	}

	data, err := json.Marshal(profile)
	if err != nil {
		slog.Info("response parse", err)

		w.WriteHeader(http.StatusBadRequest)
		return
	}

	w.WriteHeader(http.StatusOK)
	w.Write(data)
}
