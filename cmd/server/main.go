package main

import (
	"context"
	"fmt"
	"log"
	"net/http"
	"os"
	"pill-scheduler/internal/handler"
	"pill-scheduler/internal/storage"
	"strconv"
	"time"

	"github.com/jackc/pgx/v5/pgxpool"
)

func main() {
	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)

	databaseURL := os.Getenv("DATABASE_URL")
	if databaseURL == "" {
		log.Fatal("DATABASE_URL is required")
	}

	pool, err := pgxpool.New(ctx, databaseURL)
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
	periodMinutes := 60

	if value := os.Getenv("NEXT_TAKINGS_MINUTES"); value != "" {
		parsed, err := strconv.Atoi(value)
		if err != nil || parsed < 1 || parsed > 10080 {
			log.Fatal("NEXT_TAKINGS_MINUTES must be between 1 and 10080")
		}

		periodMinutes = parsed
	}

	h := handler.New(store, time.Duration(periodMinutes)*time.Minute)
	mux := http.NewServeMux()
	mux.HandleFunc("GET /health", func(w http.ResponseWriter, r *http.Request) {
		fmt.Fprintln(w, "ok")
	})
	mux.HandleFunc("GET /schedules", h.ListSchedules)
	mux.HandleFunc("GET /schedule", h.GetSchedule)
	mux.HandleFunc("POST /schedule", h.CreateSchedule)
	mux.HandleFunc("GET /next_takings", h.NextTakings)

	log.Println("Server is running on 8080")
	log.Fatal(http.ListenAndServe(":8080", mux))
}
