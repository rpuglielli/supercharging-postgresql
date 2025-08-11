-- Initialize test tables for PostgreSQL performance testing

-- Enable required extensions
CREATE EXTENSION IF NOT EXISTS pg_stat_statements;

-- 1. Prepared Statements test table
CREATE TABLE benchmark_test (
    id SERIAL PRIMARY KEY,
    data TEXT
);

-- Insert some test data (limited for quick startup)
INSERT INTO benchmark_test (data)
SELECT md5(random()::text) FROM generate_series(1, 10000);

-- 2. Indexing test table
CREATE TABLE users (
    id SERIAL PRIMARY KEY,
    name TEXT,
    email TEXT,
    age INT,
    created_at TIMESTAMP DEFAULT NOW()
);

-- Insert test data (limited for quick startup)
INSERT INTO users (name, email, age)
SELECT 
    'User ' || i,
    'user' || i || '@example.com',
    (random() * 80)::int
FROM generate_series(1, 100000) i;

-- 3. Partitioning test table
CREATE TABLE events (
    id SERIAL,
    event_type VARCHAR(50),
    user_id INT,
    event_time TIMESTAMP,
    data JSONB
) PARTITION BY RANGE (event_time);

-- Create partitions for testing
CREATE TABLE events_y2025m01 PARTITION OF events
    FOR VALUES FROM ('2025-01-01') TO ('2025-02-01');

CREATE TABLE events_y2025m02 PARTITION OF events
    FOR VALUES FROM ('2025-02-01') TO ('2025-03-01');

CREATE TABLE events_y2025m03 PARTITION OF events
    FOR VALUES FROM ('2025-03-01') TO ('2025-04-01');

-- Insert some test data
INSERT INTO events (event_type, user_id, event_time, data)
SELECT
    (ARRAY['login', 'logout', 'purchase', 'view', 'click'])[floor(random() * 5 + 1)],
    floor(random() * 1000)::int,
    timestamp '2025-01-01' + (random() * 90)::int * interval '1 day',
    json_build_object(
        'ip', '192.168.' || floor(random() * 255)::text || '.' || floor(random() * 255)::text,
        'device', (ARRAY['mobile', 'desktop', 'tablet'])[floor(random() * 3 + 1)],
        'browser', (ARRAY['chrome', 'firefox', 'safari', 'edge'])[floor(random() * 4 + 1)]
    )
FROM generate_series(1, 10000);

-- 4. COPY command test table
CREATE TABLE products (
    id SERIAL PRIMARY KEY,
    name TEXT,
    category TEXT,
    price NUMERIC(10,2),
    description TEXT
);

-- Create sample CSV file will be done in a separate script

-- 5. Read Replicas
-- This is handled by the docker-compose configuration