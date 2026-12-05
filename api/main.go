package main

import (
	"log"
	"net/http"
	"os"
	"time"

	"go-todo/config"
	"go-todo/routes"

	"github.com/joho/godotenv"
)

func main() {
	if err := godotenv.Load(); err != nil {
		log.Fatal(err)
	}

	db, err := config.ConnectDatabase()

	if err != nil {
		log.Fatal(err)
	}

	defer db.Close()

	port := os.Getenv("APP_PORT")

	if port == "" {
		port = "8080"
	}

	server := &http.Server{
		Addr:              "localhost:" + port,
		Handler:           routes.RegisterRoutes(),
		ReadHeaderTimeout: 5 * time.Second,
		ReadTimeout:       10 * time.Second,
		WriteTimeout:      10 * time.Second,
		IdleTimeout:       60 * time.Second,
	}

	log.Println("Server running on port", port)

	if err := server.ListenAndServe(); err != nil {
		log.Println(err)
	}
}
