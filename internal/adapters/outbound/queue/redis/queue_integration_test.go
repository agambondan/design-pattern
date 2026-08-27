package redis

import (
	"context"
	"os"
	"strconv"
	"testing"
	"time"
)

func TestQueue_RedisIntegration(t *testing.T) {
	addr := os.Getenv("TEST_REDIS_ADDR")
	if addr == "" {
		t.Skip("set TEST_REDIS_ADDR to run redis queue integration test")
	}
	password := os.Getenv("TEST_REDIS_PASSWORD")
	db := 0
	if v := os.Getenv("TEST_REDIS_DB"); v != "" {
		if parsed, err := strconv.Atoi(v); err == nil {
			db = parsed
		}
	}
	q, err := New(addr, password, db)
	if err != nil {
		t.Fatalf("new queue: %v", err)
	}
	ctx, cancel := context.WithTimeout(context.Background(), 3*time.Second)
	defer cancel()
	payload := []byte("hello")
	if err := q.Enqueue(ctx, "test-topic", payload); err != nil {
		t.Fatalf("enqueue: %v", err)
	}
	got, err := q.Dequeue(ctx, "test-topic")
	if err != nil {
		t.Fatalf("dequeue: %v", err)
	}
	if string(got) != string(payload) {
		t.Fatalf("expected %s got %s", payload, got)
	}
}
