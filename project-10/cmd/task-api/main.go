package main

import (
	"context"
	"log"
	"net/http"
	"os"
	"time"

	"gorm.io/driver/postgres"
	"gorm.io/gorm"
)

func main() {
	dsn := os.Getenv("TASKS_DSN")
	if dsn == "" {
		log.Fatal("задайте TASKS_DSN для подключения к учебной базе tasks_lab")
	}
	db, err := gorm.Open(postgres.Open(dsn), &gorm.Config{TranslateError: true, DisableAutomaticPing: true})
	if err != nil {
		log.Fatal("не удалось инициализировать GORM: ", err)
	}
	pool, err := db.DB()
	if err != nil {
		log.Fatal("не удалось получить пул соединений: ", err)
	}
	defer pool.Close()
	ctx, cancel := context.WithTimeout(context.Background(), 8*time.Second)
	defer cancel()
	if err := pool.PingContext(ctx); err != nil {
		log.Fatal("PostgreSQL недоступна: ", err)
	}
	router := newAPIRouter(db)
	server := &http.Server{Addr: "127.0.0.1:8080", Handler: router, ReadHeaderTimeout: 5 * time.Second, ReadTimeout: 10 * time.Second, WriteTimeout: 10 * time.Second, IdleTimeout: 60 * time.Second}
	log.Printf("CRUD API запущен: http://%s", server.Addr)
	log.Fatal(server.ListenAndServe())
}
