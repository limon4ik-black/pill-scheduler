package main

import (
	"context"
	"fmt"
	"log"
	"net/http"
	"pill-scheduler/internal/handler"
	"pill-scheduler/internal/storage"
	"time"

	"github.com/jackc/pgx/v5/pgxpool"
)

func main() {
	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)

	pool, err := pgxpool.New(
		ctx,
		"postgres://pills:pills@localhost:5432/pills?sslmode=disable",
	)
	if err != nil {
		cancel()
		log.Fatal("Error creating pool: ", err)
	}
	defer pool.Close()

	err = pool.Ping(ctx)
	cancel()

	if err != nil {
		log.Fatal("Database connection error: ", err)
	}

	log.Println("Connection to DB has been established")

	store := &storage.Storage{Pool: pool}
	h := handler.New(store)
	mux := http.NewServeMux()
	mux.HandleFunc("GET /health", func(w http.ResponseWriter, r *http.Request) {
		fmt.Fprintln(w, "ok")
	})
	mux.HandleFunc("GET /schedules", h.ListSchedules)
	mux.HandleFunc("GET /schedule", h.GetSchedule)

	log.Println("Server is running on 8080")
	log.Fatal(http.ListenAndServe(":8080", mux))
}
