package postgresnative

import (
	"context"
	"os"
	"testing"
	"time"

	port "github.com/agambondan/design-pattern/internal/port/pattern_lab_service"
)

func TestStore_SaveResult(t *testing.T) {
	dsn := os.Getenv("TEST_POSTGRES_DSN")
	if dsn == "" {
		t.Skip("set TEST_POSTGRES_DSN to run postgres-native integration test")
	}

	store, err := New(dsn)
	if err != nil {
		t.Fatalf("new store: %v", err)
	}
	defer store.Close()

	err = store.SaveResult(context.Background(), port.PatternResult{
		PatternName: "Builder",
		Category:    "creational",
		Input:       "int-test",
		Result:      "ok",
		TraceID:     "trace",
		StorageUsed: store.Name(),
		CacheUsed:   "none",
		Timestamp:   time.Now().UTC(),
	})
	if err != nil {
		t.Fatalf("save result: %v", err)
	}
}
