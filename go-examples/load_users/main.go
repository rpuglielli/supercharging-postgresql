package main

import (
	"context"
	"flag"
	"fmt"
	"log"
	"math/rand"
	"os"
	"runtime"
	"strings"
	"time"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"
)

func getEnv(k, def string) string {
	if v := os.Getenv(k); v != "" {
		return v
	}
	return def
}

func randomName(i int) string {
	return fmt.Sprintf("User %d", i)
}

func randomEmail(i int) string {
	return fmt.Sprintf("user%d@example.com", i)
}

func main() {
	dsn := flag.String("dsn", getEnv("DATABASE_URL", "postgres://postgres:postgres@localhost:5432/postgres_test?sslmode=disable"), "PostgreSQL DSN")
	total := flag.Int("n", 1000000, "Total users to insert")
	batch := flag.Int("batch", 20000, "Rows per COPY batch")
	workers := flag.Int("workers", 1, "Number of concurrent loaders (1 recommended unless DB is strong)")
	flag.Parse()

	ctx := context.Background()
	pool, err := pgxpool.New(ctx, *dsn)
	if err != nil {
		log.Fatalf("connect: %v", err)
	}
	defer pool.Close()

	// Ensure table exists
	_, err = pool.Exec(ctx, `CREATE TABLE IF NOT EXISTS users (
		id SERIAL PRIMARY KEY,
		name TEXT,
		email TEXT,
		age INT,
		created_at TIMESTAMP DEFAULT NOW()
	)`)
	if err != nil {
		log.Fatalf("create users: %v", err)
	}

	// Check current count
	var existing int
	if err := pool.QueryRow(ctx, "SELECT count(*) FROM users").Scan(&existing); err != nil {
		log.Fatalf("count users: %v", err)
	}
	toInsert := *total - existing
	if toInsert <= 0 {
		log.Printf("users already has %d >= %d rows, nothing to do", existing, *total)
		return
	}
	log.Printf("Starting COPY load of %d users (batch=%d, workers=%d, GOMAXPROCS=%d)", toInsert, *batch, *workers, runtime.GOMAXPROCS(0))
	start := time.Now()

	tasks := make(chan int, *workers)
	for i := 0; i < *workers; i++ {
		go func(workerID int) {
			for chunk := range tasks {
				ac, err := pool.Acquire(ctx)
				if err != nil {
					log.Fatalf("acquire: %v", err)
				}
				// Prepare batch rows
				rows := make([][]any, 0, chunk)
				r := rand.New(rand.NewSource(time.Now().UnixNano() + int64(workerID)))
				for i := 0; i < chunk; i++ {
					// Generate simple random age 0..80
					age := r.Intn(81)
					idx := r.Intn(1_000_000_000)
					rows = append(rows, []any{randomName(idx), randomEmail(idx), age})
				}
				copied, err := ac.Conn().CopyFrom(ctx, pgx.Identifier{"users"}, []string{"name", "email", "age"}, pgx.CopyFromRows(rows))
				ac.Release()
				if err != nil {
					log.Fatalf("copyfrom: %v", err)
				}
				log.Printf("[worker %d] copied %d rows", workerID, copied)
			}
		}(i)
	}

	remaining := toInsert
	for remaining > 0 {
		chunk := *batch
		if chunk > remaining {
			chunk = remaining
		}
		tasks <- chunk
		remaining -= chunk
	}
	close(tasks)

	// Wait for a short grace period for goroutines (simple approach)
	time.Sleep(500 * time.Millisecond)
	elapsed := time.Since(start)
	log.Printf("Done. Inserted ~%d users in %v (%.0f rows/sec)", toInsert, elapsed, float64(toInsert)/elapsed.Seconds())

	// Basic post-check
	var newCount int
	if err := pool.QueryRow(ctx, "SELECT count(*) FROM users").Scan(&newCount); err == nil {
		log.Printf("users rowcount now: %d", newCount)
	}

	_ = strings.Builder{}
}
