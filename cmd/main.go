package main

import (
	"log/slog"
	"net/http"
	"os"
	"vebinar22/internal/adapters/httpapi"
	"vebinar22/internal/adapters/storage"
	"vebinar22/internal/app"
	"vebinar22/internal/domain"
	storage2 "vebinar22/pkg/storage"
)

func main() {

	slogHandler := slog.NewJSONHandler(os.Stdout, &slog.HandlerOptions{})

	logger := slog.NewLogLogger(slogHandler, slog.LevelError)

	slog.SetDefault(slog.New(slogHandler))

	cartProductFileStorage := storage2.JsonFileStorage[[]domain.CartProduct]{
		Path: "cart_products.json",
	}

	cartProductRepo := storage.NewCartProductRepositoryImpl(
		cartProductFileStorage,
	)

	cartProductSvc := app.NewCartProductServiceImpl(
		cartProductRepo,
	)

	mux := http.NewServeMux()

	server := http.Server{
		Addr:     "localhost:9111",
		Handler:  mux,
		ErrorLog: logger,
	}

	httpapi.NewHttpApi(
		cartProductSvc,
	).Register(mux)

	err := server.ListenAndServe()
	if err != nil {
		slog.Error("Server no listen", err)
		return
	}
}

// http(Зависимость) -> App(Внутренний порт) -> repository(Внешнему порту) -> postgress(Завимость)
