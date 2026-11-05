package main

import (
	"fmt"
	"net/http"
	"vebinar22/internal/adapters/httpapi"
	"vebinar22/internal/adapters/storage"
	"vebinar22/internal/app"
	"vebinar22/internal/domain"
)

func main() {
	cartProductFileStorage := storage.JsonFileStorage[[]domain.CartProduct]{
		Path: "cart_products.json",
	}

	cartProductRepo := domain.NewCartProductRepositoryImpl(
		cartProductFileStorage,
	)

	cartProductSvc := app.NewCartProductServiceImpl(
		cartProductRepo,
	)

	mux := http.NewServeMux()

	server := http.Server{
		Addr:    "localhost:9111",
		Handler: mux,
	}

	httpapi.NewHttpApi(
		cartProductSvc,
	).Register(mux)

	err := server.ListenAndServe()
	if err != nil {
		fmt.Println(err)
		return
	}
}
