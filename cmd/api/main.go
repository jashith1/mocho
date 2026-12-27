package main

import (
	"context"
	"fmt"
	"log"
	"net/http"
	"os"

	"github.com/joho/godotenv"

	"github.com/jashith1/mocho/internal/db"
)

func main() {
	port := 8081

	if err := godotenv.Load(); err != nil {
		log.Println("failed to load .env file, falling back to environment")
	}

	ctx := context.Background()
	pool, err := db.Connect(ctx, os.Getenv("DATABASE_DSN"))
	if err != nil {
		log.Fatal(err)
	}
	defer pool.Close()
	log.Println("connected to postgresql")

	mux := http.NewServeMux()
	mux.HandleFunc("GET /health", func(w http.ResponseWriter, req *http.Request) {
		if err := pool.Ping(req.Context()); err != nil {
			http.Error(w, "database unreachable", http.StatusServiceUnavailable)
			return
		}

		w.Write([]byte("ok\n"))
	})

	log.Printf("starting HTTP server on localhost:%d", port)
	log.Fatal(http.ListenAndServe(fmt.Sprintf("localhost:%d", port), mux))
}
