package main

import (
	"context"
	"errors"
	"log"
	"net/http"
	"os"

	"github.com/Sugyk/go_forge_test_task/internal/handlers"
	"github.com/Sugyk/go_forge_test_task/internal/repository"
	usecases "github.com/Sugyk/go_forge_test_task/internal/use_cases"
	"github.com/Sugyk/go_forge_test_task/pkg/database"
)

func main() {
	listening_port := os.Getenv("LISTEN_PORT")

	ctx := context.Background()

	db, err := database.NewDbConnection(ctx)
	if err != nil {
		log.Fatalln("Error while connecting to db:", err)
	}

	if err := database.RunMigrations(db); err != nil {
		log.Fatalln("Error while running migrations:", err)
	}

	repo := repository.NewRepository(db)
	useCases := usecases.NewUseCases(repo)
	handler := handlers.NewHandler(useCases)

	mux := http.NewServeMux()

	mux.HandleFunc("POST /numbers/add", handler.NumberAddHandler)

	server := &http.Server{
		Addr:    ":" + listening_port,
		Handler: mux,
	}
	log.Println("Starting HTTP server on " + listening_port)

	if err = server.ListenAndServe(); err != nil && !errors.Is(err, http.ErrServerClosed) {
		log.Println("HTTP server error: %w", err)
		log.Println("Closing database connection")
		if err := db.Close(); err != nil {
			log.Println("Error while closing db connection:", err)
		} else {
			log.Println("Database connection closed")
		}
	}

	log.Fatalln("Server stopped")
}
