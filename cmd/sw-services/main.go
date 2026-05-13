package main

import (
	"log"
	"net/http"

	"github.com/BrajK111/sw-services/internal/config"
	"github.com/BrajK111/sw-services/internal/repository/postgres"
	"github.com/BrajK111/sw-services/internal/service"
	"github.com/BrajK111/sw-services/internal/transport/http/handler"
)

func main() {

	cfg := config.Load()

	db, err := config.NewDatabaseConnection(cfg)
	if err != nil {
		log.Fatal(err)
	}

	repository := postgres.NewSewerageRepository(db)

	sewerageService := service.NewSewerageService(
		repository,
	)

	sewerageHandler := handler.NewSewerageHandler(
		sewerageService,
	)

	mux := http.NewServeMux()

	mux.HandleFunc(
		"/sw-services/actuator/health",
		handler.HealthHandler,
	)

	mux.HandleFunc(
		"/sw-services/swc/_create",
		sewerageHandler.CreateConnection,
	)

	mux.HandleFunc(
		"/sw-services/swc/_search",
		sewerageHandler.SearchConnection,
	)

	serverAddr := ":" + cfg.ServerPort

	log.Printf("Server starting on %s", serverAddr)

	err = http.ListenAndServe(serverAddr, mux)
	if err != nil {
		log.Fatal(err)
	}
}
