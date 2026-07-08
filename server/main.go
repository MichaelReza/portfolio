package main

import (
	"log"
	"net/http"
	"os"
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

	http.HandleFunc("/", func(w http.ResponseWriter, r *http.Request) {
		w.Write([]byte("Hello from portfolio-server!"))
	})

	http.HandleFunc("/health", func(w http.ResponseWriter, r *http.Request) {
		w.WriteHeader(http.StatusOK)
		w.Write([]byte("ok"))
	})

	log.Printf("listening on :%s", port)
	log.Fatal(http.ListenAndServe(":"+port, nil))
}
