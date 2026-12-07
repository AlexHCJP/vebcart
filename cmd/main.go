package main

import (
	"database/sql"
	"fmt"
	"log/slog"
	"net/http"
	"os"
	"vebinar22/internal/adapters/httpapi"
	"vebinar22/internal/adapters/storage"
	"vebinar22/internal/app"
	"vebinar22/internal/ports"

	_ "github.com/jackc/pgx/v5/stdlib"
)

func main() {

	db, err := sql.Open("pgx", "user=postgres password=postgres host=localhost port=5434 dbname=vebinar22 sslmode=disable")
	if err != nil {
		fmt.Println(err)
		return
	}
	defer db.Close()

	slogHandler := slog.NewJSONHandler(os.Stdout, &slog.HandlerOptions{})

	logger := slog.NewLogLogger(slogHandler, slog.LevelError)

	slog.SetDefault(slog.New(slogHandler))

	//cartProductFileStorage := storage2.JsonFileStorage[[]domain.CartProduct]{
	//	Path: "cart_products.json",
	//}
	//
	//cartProductRepo := storage.NewCartProductRepositoryImpl(
	//	cartProductFileStorage,
	//)

	userRepo := storage.NewUserDbRepository(
		db,
	)
	cartRepo := storage.NewCartDbRepository(
		db,
	)
	authRepo := storage.NewAuthDbRepository(
		db,
	)

	cartProductSvc := app.NewCartProductServiceImpl(
		func() ports.CartProductRepository {
			return storage.NewCartProductDBRepositoryImpl(
				db,
			)
		},
	)

	userSvc := app.NewUserService(
		cartRepo,
		userRepo,
	)
	authSrv := app.NewAuthService(authRepo)

	mux := http.NewServeMux()

	server := http.Server{
		Addr:     "localhost:9111",
		Handler:  httpapi.LogMiddleware(mux),
		ErrorLog: logger,
	}

	httpapi.NewCartProductHandlers(
		cartProductSvc,
	).Register(mux)
	httpapi.NewUserHandler(
		userSvc,
	).Register(mux)
	httpapi.NewAuthHandlers(
		authSrv,
	).Register(mux)

	err = server.ListenAndServe()
	if err != nil {
		slog.Error("Server no listen", err)
		return
	}
}

// http(Зависимость) -> App(Внутренний порт) -> repository(Внешнему порту) -> postgress(Завимость)
