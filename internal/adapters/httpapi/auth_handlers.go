package httpapi

import (
	"encoding/json"
	"log/slog"
	"net/http"
	"vebinar22/internal/ports"
)

type AuthHandlers struct {
	authSrv ports.AuthService
}

func NewAuthHandlers(authSrv ports.AuthService) *AuthHandlers {
	return &AuthHandlers{
		authSrv: authSrv,
	}
}

func (api *AuthHandlers) Register(mux *http.ServeMux) {
	mux.Handle("POST /register", logMiddleware(http.HandlerFunc(api.register)))
	mux.Handle("POST /login", logMiddleware(http.HandlerFunc(api.login)))
}

type loginData struct {
	Email    string `json:"email"`
	Password string `json:"password"`
}

func (handler *AuthHandlers) login(w http.ResponseWriter, r *http.Request) {

	var data *loginData
	err := json.NewDecoder(r.Body).Decode(&data)
	if err != nil {
		slog.Info("data decode", err)
		return
	}

	token, err := handler.authSrv.Auth(data.Email, data.Password)

	if err != nil {
		slog.Info("service", err)

		w.WriteHeader(http.StatusBadRequest)
		return
	}

	w.WriteHeader(http.StatusOK)
	w.Write([]byte(token))

}

type registerData struct {
	Name     string `json:"name"`
	Email    string `json:"email"`
	Password string `json:"password"`
}

func (handler *AuthHandlers) register(w http.ResponseWriter, r *http.Request) {

	var data *registerData
	err := json.NewDecoder(r.Body).Decode(&data)
	if err != nil {
		slog.Info("data decode", err)
		return
	}

	err = handler.authSrv.Register(data.Name, data.Email, data.Password)

	if err != nil {
		slog.Info("service", err)

		w.WriteHeader(http.StatusBadRequest)
		return
	}

	w.WriteHeader(http.StatusOK)

}
