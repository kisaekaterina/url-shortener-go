package main

import (
	"log"
	"net/http"
	"time"

	"github.com/kisaekaterina/url-shortener-go/internal/app"
)

func main() {
	server := &http.Server{
		Addr:              ":8080",
		Handler:           app.New(),
		ReadHeaderTimeout: 5 * time.Second,
		ReadTimeout:       10 * time.Second,
		WriteTimeout:      10 * time.Second,
	}
	log.Println("Server started: http://localhost:8080")
	log.Fatal(server.ListenAndServe())
}
