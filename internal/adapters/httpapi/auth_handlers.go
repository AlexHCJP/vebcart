package httpapi

import (
	"encoding/json"
	"log/slog"
	"net/http"
	"vebinar22/internal/ports"
	"vebinar22/pkg/response"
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
	mux.HandleFunc("POST /register", api.register)
	mux.HandleFunc("POST /login", api.login)
}

type loginData struct {
	Email    string `json:"email"`
	Password string `json:"password"`
}

type logitResponse struct {
	AccessToken string `json:"access_token"`
}

func (handler *AuthHandlers) login(w http.ResponseWriter, r *http.Request) {

	var data *loginData
	err := json.NewDecoder(r.Body).Decode(&data)
	if err != nil {
		response.ErrorUnprocessable(w, nil)
		return
	}

	token, err := handler.authSrv.Auth(data.Email, data.Password)

	if err != nil {
		slog.Info("service", err)
		response.Error(w, http.StatusBadRequest, "can`t token create")
		return
	}

	response.OK(w, logitResponse{token})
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
		response.ErrorUnprocessable(w, nil)
		return
	}

	err = handler.authSrv.Register(data.Name, data.Email, data.Password)

	if err != nil {
		slog.Info("service", err)

		response.Error(w, http.StatusBadRequest, "can`t register")
		return
	}

	response.OK(w, nil)
}
