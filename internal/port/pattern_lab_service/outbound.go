package port

import (
	"context"
	"time"

	acc "github.com/agambondan/design-pattern/internal/domain/accounting"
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

// AccountRepository handles chart-of-account retrieval/management.
type AccountRepository interface {
	GetByCode(ctx context.Context, tenantID, code string) (acc.Account, error)
	Upsert(ctx context.Context, tenantID string, account acc.Account) error
}

// JournalRepository handles journal drafts and posted entries.
type JournalRepository interface {
	SaveDraft(ctx context.Context, draft acc.JournalDraft) error
	GetDraft(ctx context.Context, tenantID, draftID string) (acc.JournalDraft, error)
	SaveEntry(ctx context.Context, entry acc.JournalEntry) error
	GetEntryByDocRef(ctx context.Context, tenantID, docRef string) (acc.JournalEntry, bool, error)
}

// LedgerRepository handles ledger balance projection and reporting reads.
type LedgerRepository interface {
	ApplyEntry(ctx context.Context, entry acc.JournalEntry) error
	TrialBalance(ctx context.Context, tenantID, period string) ([]acc.LedgerBalance, error)
	Movements(ctx context.Context, tenantID, period, accountCode string) ([]acc.JournalLine, error)
}

// PostingPolicyPort controls if and how posting is allowed.
type PostingPolicyPort interface {
	CanPost(ctx context.Context, tenantID, period string) error
}

// ExchangeRatePort provides conversion rate stubs for future multi-currency support.
type ExchangeRatePort interface {
	Rate(ctx context.Context, base, quote, period string) (float64, error)
}

// EventBusPort emits domain events (observer/command integration).
type EventBusPort interface {
	Publish(ctx context.Context, topic string, payload any) error
}

// Queue is a generic worker queue contract for PatternLabService.
type Queue interface {
	Enqueue(ctx context.Context, topic string, payload []byte) error
	Dequeue(ctx context.Context, topic string) ([]byte, error)
	Ack(ctx context.Context, topic string, payload []byte) error
	Nack(ctx context.Context, topic string, payload []byte) error
}
