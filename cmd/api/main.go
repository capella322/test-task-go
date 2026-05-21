package main

import (
	"log"
	"net/http"
	"os"
	"time"

	apphttp "org-structure-api/internal/http"
	"org-structure-api/internal/storage"
)

func main() {
	db, err := storage.Open(storage.ConfigFromEnv())
	if err != nil {
		log.Fatalf("database connection failed: %v", err)
	}

	handler := apphttp.NewHandler(db)

	server := &http.Server{
		Addr:              ":" + env("APP_PORT", "8080"),
		Handler:           handler.Routes(),
		ReadHeaderTimeout: 5 * time.Second,
	}

	log.Printf("api is listening on %s", server.Addr)
	if err := server.ListenAndServe(); err != nil && err != http.ErrServerClosed {
		log.Fatalf("server stopped: %v", err)
	}
}

func env(key, fallback string) string {
	value := os.Getenv(key)
	if value == "" {
		return fallback
	}
	return value
}
