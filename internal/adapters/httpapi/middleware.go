package httpapi

import (
	"log/slog"
	"net/http"
)

func loghttp(fu func(w http.ResponseWriter, r *http.Request)) func(w http.ResponseWriter, r *http.Request) {
	return func(w http.ResponseWriter, r *http.Request) {
		slog.Info("HTTP", "Method", r.Method, "URL", r.URL.Path)
		fu(w, r)
	}
}
