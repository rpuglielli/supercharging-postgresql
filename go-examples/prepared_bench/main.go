package main

import (
	"context"
	"flag"
	"fmt"
	"log"
	"math/rand"
	"os"
	"runtime"
	"sync"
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

func ensureBenchmarkRows(ctx context.Context, pool *pgxpool.Pool, want int) error {
	var count int
	if err := pool.QueryRow(ctx, "SELECT count(*) FROM benchmark_test").Scan(&count); err != nil {
		return err
	}
	if count >= want {
		return nil
	}
	delta := want - count
	log.Printf("[prepared_bench] Seeding benchmark_test with %d additional rows...", delta)
	_, err := pool.Exec(ctx, "INSERT INTO benchmark_test (data) SELECT md5(random()::text) FROM generate_series(1, $1)", delta)
	return err
}

func workerPrepared(ctx context.Context, pool *pgxpool.Pool, idRange int, iterations int, wg *sync.WaitGroup, latencies *[]time.Duration) {
	defer wg.Done()
	conn, err := pool.Acquire(ctx)
	if err != nil {
		log.Printf("acquire: %v", err)
		return
	}
	defer conn.Release()

	// Prepare statement on this physical connection
	_, err = conn.Exec(ctx, "PREPARE get_row (int4) AS SELECT id, data FROM benchmark_test WHERE id = $1")
	if err != nil {
		log.Printf("prepare: %v", err)
	}

	r := rand.New(rand.NewSource(time.Now().UnixNano()))
	for i := 0; i < iterations; i++ {
		id := r.Intn(idRange-1) + 1
		start := time.Now()
		row := conn.QueryRow(ctx, "EXECUTE get_row($1)", id)
		var idOut int
		var data string
		if err := row.Scan(&idOut, &data); err != nil && err != pgx.ErrNoRows {
			log.Printf("scan: %v", err)
		}
		*latencies = append(*latencies, time.Since(start))
	}
}

func main() {
	dsn := flag.String("dsn", getEnv("DATABASE_URL", "postgres://postgres:postgres@localhost:5432/postgres_test?sslmode=disable"), "PostgreSQL DSN")
	ensureRows := flag.Int("ensureRows", 1000000, "Ensure benchmark_test has at least this many rows")
	workers := flag.Int("workers", runtime.NumCPU(), "Number of concurrent workers")
	iters := flag.Int("iters", 50000, "Total iterations per worker")
	idRange := flag.Int("idRange", 1000000, "ID range to query (1..idRange)")
	flag.Parse()

	ctx := context.Background()
	pool, err := pgxpool.New(ctx, *dsn)
	if err != nil {
		log.Fatalf("connect: %v", err)
	}
	defer pool.Close()

	// Ensure table exists
	_, err = pool.Exec(ctx, `CREATE TABLE IF NOT EXISTS benchmark_test (id SERIAL PRIMARY KEY, data TEXT)`)
	if err != nil {
		log.Fatalf("create table: %v", err)
	}

	if err := ensureBenchmarkRows(ctx, pool, *ensureRows); err != nil {
		log.Fatalf("seed: %v", err)
	}

	log.Printf("[prepared_bench] Starting with %d workers x %d iters (total %d queries)", *workers, *iters, *workers**iters)
	startAll := time.Now()
	var wg sync.WaitGroup
	latencies := make([][]time.Duration, *workers)
	for w := 0; w < *workers; w++ {
		wg.Add(1)
		latList := make([]time.Duration, 0, *iters)
		latencies[w] = latList
		go func(wi int) {
			// pass pointer to inner slice within a wrapper struct to avoid race; protect with mutex
			// To keep minimal, collect only per-worker totals
			defer wg.Done()
			conn, err := pool.Acquire(ctx)
			if err != nil {
				log.Printf("acquire: %v", err)
				return
			}
			defer conn.Release()
			_, err = conn.Exec(ctx, "PREPARE get_row (int4) AS SELECT id, data FROM benchmark_test WHERE id = $1")
			if err != nil {
				log.Printf("prepare: %v", err)
			}
			r := rand.New(rand.NewSource(time.Now().UnixNano()))
			for i := 0; i < *iters; i++ {
				id := r.Intn(*idRange-1) + 1
				start := time.Now()
				row := conn.QueryRow(ctx, "EXECUTE get_row($1)", id)
				var idOut int
				var data string
				if err := row.Scan(&idOut, &data); err != nil && err != pgx.ErrNoRows {
					log.Printf("scan: %v", err)
				}
				latencies[wi] = append(latencies[wi], time.Since(start))
			}
		}(w)
	}
	wg.Wait()
	totalDur := time.Since(startAll)
	totalQueries := *workers * *iters
	qps := float64(totalQueries) / totalDur.Seconds()
	// Compute simple latency stats
	var sum time.Duration
	var min = time.Hour
	var max time.Duration
	for w := 0; w < *workers; w++ {
		for _, d := range latencies[w] {
			sum += d
			if d < min {
				min = d
			}
			if d > max {
				max = d
			}
		}
	}
	avg := time.Duration(int64(sum) / int64(totalQueries))
	fmt.Printf("[prepared_bench] Done. total=%d queries, elapsed=%v, qps=%.1f, avg=%v, min=%v, max=%v\n", totalQueries, totalDur, qps, avg, min, max)
}
