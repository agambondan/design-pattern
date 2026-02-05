CREATE TABLE IF NOT EXISTS pattern_results (
    id BIGSERIAL PRIMARY KEY,
    pattern_name TEXT NOT NULL,
    category TEXT NOT NULL,
    input TEXT NOT NULL,
    result TEXT NOT NULL,
    trace_id TEXT NOT NULL,
    storage_used TEXT NOT NULL,
    cache_used TEXT NOT NULL,
    executed_at TIMESTAMPTZ NOT NULL
);
