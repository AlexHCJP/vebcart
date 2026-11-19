package httpapi

import (
	"encoding/json"
	"log/slog"
	"net/http"
	"strconv"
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
	mux.HandleFunc("GET /profile", handler.profile)
	mux.HandleFunc("POST /register", handler.register)
}

func (handler *UserHandlers) profile(w http.ResponseWriter, r *http.Request) {
	id := r.Header.Get("Authorization")

	userId, err := strconv.Atoi(id)
	if err != nil {
		slog.Info("data decode", err)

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

type registerData struct {
	Name     string `json:"name"`
	Email    string `json:"email"`
	Password string `json:"password"`
}

func (handler *UserHandlers) register(w http.ResponseWriter, r *http.Request) {

	var data *registerData
	err := json.NewDecoder(r.Body).Decode(&data)
	if err != nil {
		slog.Info("data decode", err)
		return
	}

	err = handler.userSrv.Register(data.Name, data.Email, data.Password)

	if err != nil {
		slog.Info("service", err)

		w.WriteHeader(http.StatusBadRequest)
		return
	}

	w.WriteHeader(http.StatusOK)

}
