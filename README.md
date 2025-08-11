# PostgreSQL Performance Testing Environment

This repository contains a Docker Compose setup for testing PostgreSQL performance techniques described in the accompanying article [Supercharging PostgreSQL: 5 Powerful Techniques for Enhanced Performance and Scalability](https://medium.com/@itsmerob/supercharging-postgresql-5-powerful-techniques-for-enhanced-performance-and-scalability-692362eebd0a).

## Quick Start

1. Make sure you have [Docker](https://www.docker.com/get-started) and [Docker Compose](https://docs.docker.com/compose/install/) installed.

2. Clone this repository:
   ```bash
   git clone https://github.com/rpuglielli/supercharging-postgresql.git
   cd postgres
   ```

3. Start the PostgreSQL environment:
   ```bash
   docker compose up -d
   ```

4. Access pgAdmin to interact with the database:
   - Open your browser and navigate to: http://localhost:5050
   - Login with:
     - Email: admin@example.com
     - Password: admin
   - Add a new server connection:
     - Name: PostgreSQL Performance Test
     - Host: postgres
     - Port: 5432
     - Username: postgres
     - Password: postgres
     - Database: postgres_test

## What's Included

This Docker Compose setup includes:

1. **PostgreSQL 15** - Configured with performance-optimized settings
2. **pgAdmin 4** - Web-based PostgreSQL administration tool
3. **Test Data** - Pre-loaded tables and data for testing all techniques from the article:
   - Prepared statements test table
   - Indexing test table with sample data
   - Partitioned tables for range partitioning tests
   - Sample data for COPY command testing

## Testing the Performance Techniques

### 1. Prepared Statements

Connect to the database and run:

```sql
-- Regular query
EXPLAIN ANALYZE SELECT * FROM benchmark_test WHERE id = 5000;

-- Prepared statement
PREPARE find_record (int) AS 
SELECT * FROM benchmark_test WHERE id = $1;

EXPLAIN ANALYZE EXECUTE find_record(5000);
```

### 2. Indexing

Test the performance difference with and without indexes:

```sql
-- Query without index
EXPLAIN ANALYZE SELECT * FROM users WHERE age BETWEEN 21 AND 35;

-- Create an index
CREATE INDEX idx_users_age ON users(age);

-- Same query with index
EXPLAIN ANALYZE SELECT * FROM users WHERE age BETWEEN 21 AND 35;
```

### 3. Table Partitioning

Explore the partitioned events table:

```sql
-- Insert data into specific time periods
INSERT INTO events (event_type, user_id, event_time, data)
VALUES ('login', 123, '2025-01-15 08:30:00', '{"ip": "192.168.1.1"}');

-- Query data from a specific partition
EXPLAIN ANALYZE SELECT * FROM events 
WHERE event_time BETWEEN '2025-01-01' AND '2025-01-31';
```

### 4. COPY Command

Test bulk data loading:

```sql
-- Load data using COPY
COPY products(name, category, price, description)
FROM '/tmp/postgres_test_data/products.csv'
WITH (FORMAT csv, HEADER true);

-- Compare with INSERT performance
INSERT INTO products(name, category, price, description)
VALUES ('Test Product', 'Test Category', 99.99, 'Test Description');
```

### 5. Read Replicas

While the full read replica setup requires multiple servers, you can explore the configuration in the article.

## Go Examples

You can run scalable examples in Go to test with millions of rows.

Prerequisites:
- Go 1.21+
- Docker Compose environment running (see Quick Start above)

Set your DATABASE_URL (or pass with -dsn flag):
```bash
export DATABASE_URL='postgres://postgres:postgres@localhost:5432/postgres_test?sslmode=disable'
```

1) Bulk-load users at scale (COPY via pgx CopyFrom)
```bash
# Insert 5 million users in batches of 20k using 2 workers
GO111MODULE=on go run ./go-examples/load_users -n 5000000 -batch 20000 -workers 2
```

2) Benchmark prepared statements over large tables
```bash
# Ensure 1M rows in benchmark_test, then run 4 workers x 25k queries each
GO111MODULE=on go run ./go-examples/prepared_bench -ensureRows 1000000 -workers 4 -iters 25000 -idRange 1000000
```

3) Measure index impact on large-range queries
```bash
# Ensure 5M users, then run queries before/after creating an index on age
GO111MODULE=on go run ./go-examples/query_bench -ensureRows 5000000 -runs 5 -minAge 21 -maxAge 35 -dropIndex=true
# Now with the index (and prefer index scans)
GO111MODULE=on go run ./go-examples/query_bench -ensureRows 5000000 -runs 5 -minAge 21 -maxAge 35 -setupIndex=true
```

Tips:
- Increase numbers progressively based on your machine resources.
- You can tweak postgres memory settings in docker-compose.yml if needed for large loads.

## Stopping the Environment

To stop and remove all containers:

```bash
docker compose down
```

To stop and remove all containers including volumes (this will delete all data):

```bash
docker compose down -v
```
