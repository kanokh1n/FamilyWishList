package main

import (
	"FamilyWishList/internal/handler"
	"FamilyWishList/internal/middleware"
	"FamilyWishList/internal/service"
	"FamilyWishList/internal/storage"
	"log"
	"net/http"
	"os"
)

func main() {
	log.Println("Starting server...")
	postgresConn := os.Getenv("POSTGRES_CONN")

	mux := http.NewServeMux()

	pgx, err := storage.NewPostgresStorage(postgresConn)
	if err != nil {
		log.Fatal(err)
		return
	}

	log.Println("Postgres connected!")

	userService := service.NewUserService(pgx)
	gameService := service.NewGameService(pgx)

	h := handler.NewHandler(userService, gameService)

	mux.HandleFunc("POST /register", h.CreatePlayer)
	mux.HandleFunc("POST /login", h.Login)
	mux.Handle("POST /game", middleware.Auth(http.HandlerFunc(h.CreateGame)))
	mux.Handle("GET /game/{id}", middleware.Auth(http.HandlerFunc(h.GetGameById)))
	mux.Handle("GET /game", middleware.Auth(http.HandlerFunc(h.GetAllGames)))
	mux.Handle("DELETE /game/{id}", middleware.Auth(http.HandlerFunc(h.DeleteGameById)))

	log.Println("Server listening on :8080")
	err = http.ListenAndServe(":8080", mux)
	if err != nil {
		log.Fatal(err)
		return
	}

}
