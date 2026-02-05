package port

import (
	"context"
	"time"
)

// PatternResult is the canonical persisted payload for pattern execution.
type PatternResult struct {
	PatternName string
	Category    string
	Input       string
	Result      string
	TraceID     string
	StorageUsed string
	CacheUsed   string
	Timestamp   time.Time
}

// PatternResultStore persists PatternResult into storage backends.
type PatternResultStore interface {
	SaveResult(ctx context.Context, result PatternResult) error
	Ping(ctx context.Context) error
	Close() error
	Name() string
}

// CachePort provides a cache abstraction.
type CachePort interface {
	Get(ctx context.Context, key string) (value string, found bool, err error)
	Set(ctx context.Context, key, value string, ttl time.Duration) error
	Delete(ctx context.Context, key string) error
	Close() error
	Name() string
}

// AuditPort stores request/response traces.
type AuditPort interface {
	SaveCall(ctx context.Context, service, method string, request, response any) error
	Ping(ctx context.Context) error
	Close() error
	Name() string
}

// Queue is a generic worker queue contract for PatternLabService.
type Queue interface {
	Enqueue(ctx context.Context, topic string, payload []byte) error
	Dequeue(ctx context.Context, topic string) ([]byte, error)
	Ack(ctx context.Context, topic string, payload []byte) error
	Nack(ctx context.Context, topic string, payload []byte) error
}
