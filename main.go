package main

import (
	"fmt"
	"log"
	"net/http"
	"os"

	"github.com/go-chi/chi/v5"
	core "github.com/go-chi/cors"
	"github.com/lpernett/godotenv"
)

func main() {
	fmt.Println("Hello, World!")
	err := godotenv.Load(".env")
	if err != nil {
		log.Fatal("Error loading .env file")
	}
	portString := os.Getenv("Port")

	if portString == "" {
		log.Fatal("PORT is not found in the enc")
	}

	router := chi.NewRouter()
	router.Use(core.Handler(core.Options{
		AllowedOrigins:   []string{"*"},
		AllowedMethods:   []string{"GET", "POST", "PUT", "DELETE", "OPTIONS"},
		AllowedHeaders:   []string{"Accept", "Authorization", "Content-Type", "X-CSRF-Token"},
		ExposedHeaders:   []string{"Link"},
		AllowCredentials: false,
		MaxAge:           300,
	}))

	srv := &http.Server{
		Handler: router,
		Addr:    fmt.Sprintf(":%s", portString),
	}
	log.Println("Starting server on port", portString)

	errors := srv.ListenAndServe()
	if errors != nil {
		log.Fatal("Server failed to start:", err)
	}

	fmt.Println("Port:", portString)

}
