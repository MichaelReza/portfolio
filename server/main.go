package main

import (
	"log"
	"net/http"
	"os"

	"github.com/rs/cors"
)

var allowedOrigins = map[string]bool{
	"https://michaelreza.com":     true,
	"https://www.michaelreza.com": true,
	"https://api.michaelreza.com": true,
}

func main() {
	port := os.Getenv("PORT")
	if port == "" {
		port = "8080"
	}

	mux := http.NewServeMux()

	mux.HandleFunc("/", func(w http.ResponseWriter, r *http.Request) {
		w.Write([]byte("Hello from portfolio-server!"))
	})

	mux.HandleFunc("/health", func(w http.ResponseWriter, r *http.Request) {
		w.WriteHeader(http.StatusOK)
		w.Write([]byte("ok"))
	})

	c := cors.New(cors.Options{
		AllowedOrigins: []string{
			"http://michaelreza.com",
			"http://api.michaelreza.com",
			"http://www.michaelreza.com",
			"http://www.api.michaelreza.com",
			"https://michaelreza.com",
			"https://api.michaelreza.com",
			"https://www.michaelreza.com",
			"https://www.api.michaelreza.com",
		},
		AllowedMethods:   []string{"GET", "POST", "PUT", "DELETE", "OPTIONS"},
		AllowedHeaders:   []string{"Content-Type", "Authorization"},
		AllowCredentials: true,
	})

	handler := c.Handler(mux)

	log.Printf("listening on :%s", port)
	log.Fatal(http.ListenAndServe(":"+port, handler))
}
