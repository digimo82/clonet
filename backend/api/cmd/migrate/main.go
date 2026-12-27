package main

import (
	"context"
	"fmt"
	"log"
	"os"
	"path/filepath"
	"strings"
	"time"

	"github.com/jackc/pgx/v5/pgxpool"

	"github.com/digimo82/clonet/backend/api/internal/migrate"
)

func main() {
	databaseURL := strings.TrimSpace(os.Getenv("CLONET_DATABASE_URL"))
	if databaseURL == "" {
		log.Fatal("CLONET_DATABASE_URL is required")
	}
	directory := strings.TrimSpace(os.Getenv("CLONET_MIGRATIONS_DIR"))
	if directory == "" {
		directory = "./migrations"
	}
	directory, err := filepath.Abs(directory)
	if err != nil {
		log.Fatalf("resolve migrations directory: %v", err)
	}

	ctx, cancel := context.WithTimeout(context.Background(), 2*time.Minute)
	defer cancel()
	pool, err := pgxpool.New(ctx, databaseURL)
	if err != nil {
		log.Fatalf("configure PostgreSQL: %v", err)
	}
	defer pool.Close()
	if err := pool.Ping(ctx); err != nil {
		log.Fatalf("connect to PostgreSQL: %v", err)
	}

	applied, err := migrate.Apply(ctx, pool, directory)
	if err != nil {
		log.Fatalf("apply migrations: %v", err)
	}
	if len(applied) == 0 {
		fmt.Println("CLONET database schema is already up to date.")
		return
	}
	for _, name := range applied {
		fmt.Printf("Applied %s\n", name)
	}
}
