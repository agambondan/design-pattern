package redis

import (
	"context"
	"os"
	"testing"
	"time"
)

func TestCache_SetGetDelete(t *testing.T) {
	addr := os.Getenv("TEST_REDIS_ADDR")
	if addr == "" {
		t.Skip("set TEST_REDIS_ADDR to run redis integration test")
	}

	cache, err := New(addr, "", 0, "test")
	if err != nil {
		t.Fatalf("new cache: %v", err)
	}
	defer cache.Close()

	if err := cache.Set(context.Background(), "k", "v", time.Minute); err != nil {
		t.Fatalf("set: %v", err)
	}
	value, found, err := cache.Get(context.Background(), "k")
	if err != nil {
		t.Fatalf("get: %v", err)
	}
	if !found || value != "v" {
		t.Fatalf("unexpected cache value found=%v value=%q", found, value)
	}

	if err := cache.Delete(context.Background(), "k"); err != nil {
		t.Fatalf("delete: %v", err)
	}
}
