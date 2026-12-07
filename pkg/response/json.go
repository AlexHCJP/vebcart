package response

import (
	"encoding/json"
	"net/http"
)

type ResponseData struct {
	Message string `json:"message,omitempty"`
	Data    any    `json:"data"`
}

func JSON(w http.ResponseWriter, statusCode int, message string, data any) {
	w.WriteHeader(statusCode)
	w.Header().Add("Content-Type", "application/json")
	json.NewEncoder(w).Encode(ResponseData{
		Message: message,
		Data:    data,
	})
}

func Error(w http.ResponseWriter, statusCode int, message string) {
	JSON(w, statusCode, message, nil)
}

func OK(w http.ResponseWriter, data any) {
	JSON(w, http.StatusOK, "", data)
}

func ErrorUnprocessable(w http.ResponseWriter, data any) {
	JSON(w, http.StatusUnprocessableEntity, "", data)
}
