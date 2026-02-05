package postgresnative

import (
	"context"
	"database/sql"

	port "github.com/agambondan/design-pattern/internal/port/pattern_lab_service"
	_ "github.com/jackc/pgx/v5/stdlib"
)

type Store struct {
	db *sql.DB
}

func New(dsn string) (*Store, error) {
	db, err := sql.Open("pgx", dsn)
	if err != nil {
		return nil, err
	}
	s := &Store{db: db}
	if err := s.migrate(context.Background()); err != nil {
		_ = db.Close()
		return nil, err
	}
	return s, nil
}

func (s *Store) migrate(ctx context.Context) error {
	_, err := s.db.ExecContext(ctx, `CREATE TABLE IF NOT EXISTS pattern_results (
id BIGSERIAL PRIMARY KEY,
pattern_name TEXT NOT NULL,
category TEXT NOT NULL,
input TEXT NOT NULL,
result TEXT NOT NULL,
trace_id TEXT NOT NULL,
storage_used TEXT NOT NULL,
cache_used TEXT NOT NULL,
executed_at TIMESTAMPTZ NOT NULL
)`)
	return err
}

func (s *Store) SaveResult(ctx context.Context, result port.PatternResult) error {
	_, err := s.db.ExecContext(ctx, `INSERT INTO pattern_results
(pattern_name, category, input, result, trace_id, storage_used, cache_used, executed_at)
VALUES ($1,$2,$3,$4,$5,$6,$7,$8)`,
		result.PatternName,
		result.Category,
		result.Input,
		result.Result,
		result.TraceID,
		result.StorageUsed,
		result.CacheUsed,
		result.Timestamp,
	)
	return err
}

func (s *Store) Ping(ctx context.Context) error { return s.db.PingContext(ctx) }
func (s *Store) Close() error                   { return s.db.Close() }
func (s *Store) Name() string                   { return "postgres-native" }
func (s *Store) DB() *sql.DB                    { return s.db }
