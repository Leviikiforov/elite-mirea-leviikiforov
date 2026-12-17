package main

import (
	"log"
	"net/http"
	"time"

	"example.com/go-practice-01/project-08/internal/httpdemo"
)

func main() {
	handler := httpdemo.NewHandler(httpdemo.NewStore())
	server := &http.Server{
		Addr:              "127.0.0.1:8080",
		Handler:           handler,
		ReadHeaderTimeout: 5 * time.Second,
		ReadTimeout:       10 * time.Second,
		WriteTimeout:      10 * time.Second,
		IdleTimeout:       60 * time.Second,
	}
	log.Printf("HTTP-сервер запущен: http://%s", server.Addr)
	log.Fatal(server.ListenAndServe())
}
