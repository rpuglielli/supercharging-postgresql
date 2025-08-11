package main

import (
	"context"
	"flag"
	"fmt"
	"log"
	"math/rand"
	"os"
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

func ensureUsers(ctx context.Context, pool *pgxpool.Pool, want int) error {
	// Ensure table
	_, err := pool.Exec(ctx, `CREATE TABLE IF NOT EXISTS users (
		id SERIAL PRIMARY KEY,
		name TEXT,
		email TEXT,
		age INT,
		created_at TIMESTAMP DEFAULT NOW()
	)`)
	if err != nil {
		return err
	}
	var count int
	if err := pool.QueryRow(ctx, "SELECT count(*) FROM users").Scan(&count); err != nil {
		return err
	}
	if count >= want {
		return nil
	}
	delta := want - count
	log.Printf("[query_bench] Seeding users with %d rows via COPY...", delta)
	// Generate rows and copy in chunks
	batch := 20000
	for remaining := delta; remaining > 0; remaining -= batch {
		chunk := batch
		if chunk > remaining {
			chunk = remaining
		}
		rows := make([][]any, 0, chunk)
		r := rand.New(rand.NewSource(time.Now().UnixNano()))
		for i := 0; i < chunk; i++ {
			age := r.Intn(81)
			idx := r.Intn(1_000_000_000)
			rows = append(rows, []any{fmt.Sprintf("User %d", idx), fmt.Sprintf("user%d@example.com", idx), age})
		}
		ac, err := pool.Acquire(ctx)
		if err != nil {
			return err
		}
		_, err = ac.Conn().CopyFrom(ctx, pgx.Identifier{"users"}, []string{"name", "email", "age"}, pgx.CopyFromRows(rows))
		ac.Release()
		if err != nil {
			return err
		}
	}
	return nil
}

func timeQuery(ctx context.Context, pool *pgxpool.Pool, sql string, args ...any) (time.Duration, error) {
	start := time.Now()
	var sink int64
	if err := pool.QueryRow(ctx, sql, args...).Scan(&sink); err != nil {
		return 0, err
	}
	return time.Since(start), nil
}

func main() {
	dsn := flag.String("dsn", getEnv("DATABASE_URL", "postgres://postgres:postgres@localhost:5432/postgres_test?sslmode=disable"), "PostgreSQL DSN")
	ensureRows := flag.Int("ensureRows", 2000000, "Ensure users has at least this many rows")
	minAge := flag.Int("minAge", 30, "Min age in predicate")
	maxAge := flag.Int("maxAge", 30, "Max age in predicate")
	runs := flag.Int("runs", 5, "Number of runs per scenario")
	setupIndex := flag.Bool("setupIndex", false, "Create index on users(age) before benchmark")
	dropIndex := flag.Bool("dropIndex", false, "Drop index users(age) before benchmark")
	flag.Parse()

	ctx := context.Background()
	pool, err := pgxpool.New(ctx, *dsn)
	if err != nil {
		log.Fatalf("connect: %v", err)
	}
	defer pool.Close()

	if err := ensureUsers(ctx, pool, *ensureRows); err != nil {
		log.Fatalf("ensure users: %v", err)
	}

	if *dropIndex {
		_, _ = pool.Exec(ctx, "DROP INDEX IF EXISTS idx_users_age")
	}
	if *setupIndex {
		log.Printf("Creating index idx_users_age on users(age)...")
		_, err := pool.Exec(ctx, "CREATE INDEX IF NOT EXISTS idx_users_age ON users(age)")
		if err != nil {
			log.Fatalf("create index: %v", err)
		}
	}

	predicate := fmt.Sprintf("age BETWEEN %d AND %d", *minAge, *maxAge)
	query := fmt.Sprintf("SELECT count(*) FROM users WHERE %s", predicate)

	log.Printf("[query_bench] Running %d runs WITHOUT forcing index... (%s)", *runs, predicate)
	for i := 0; i < *runs; i++ {
		d, err := timeQuery(ctx, pool, query)
		if err != nil {
			log.Fatalf("query: %v", err)
		}
		log.Printf("run %d: %v", i+1, d)
	}

	// Encourage index usage by narrowing predicate or disabling seqscan
	_, _ = pool.Exec(ctx, "SET enable_seqscan = off")
	log.Printf("[query_bench] Running %d runs WITH index preference (enable_seqscan=off)...", *runs)
	for i := 0; i < *runs; i++ {
		d, err := timeQuery(ctx, pool, query)
		if err != nil {
			log.Fatalf("query (indexed): %v", err)
		}
		log.Printf("run %d (idx): %v", i+1, d)
	}
}
