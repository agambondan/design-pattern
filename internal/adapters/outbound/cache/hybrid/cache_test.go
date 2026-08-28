package hybrid

import (
	"context"
	"errors"
	"testing"
	"time"
)

type fakeCache struct {
	name     string
	value    string
	found    bool
	getErr   error
	setCalls int
	delCalls int
}

func (f *fakeCache) Get(context.Context, string) (string, bool, error) {
	return f.value, f.found, f.getErr
}

func (f *fakeCache) Set(context.Context, string, string, time.Duration) error {
	f.setCalls++
	return nil
}
func (f *fakeCache) Delete(context.Context, string) error { f.delCalls++; return nil }
func (f *fakeCache) Close() error                         { return nil }
func (f *fakeCache) Name() string                         { return f.name }

func TestCache_GetFallback(t *testing.T) {
	primary := &fakeCache{name: "redis", getErr: errors.New("down")}
	fallback := &fakeCache{name: "inmem", value: "v", found: true}
	c := New(primary, fallback)

	got, found, err := c.Get(context.Background(), "k")
	if err != nil {
		t.Fatalf("unexpected err: %v", err)
	}
	if !found || got != "v" {
		t.Fatalf("unexpected fallback result found=%v val=%q", found, got)
	}
}

func TestCache_SetDeleteBestEffort(t *testing.T) {
	primary := &fakeCache{name: "redis"}
	fallback := &fakeCache{name: "inmem"}
	c := New(primary, fallback)

	_ = c.Set(context.Background(), "k", "v", time.Second)
	_ = c.Delete(context.Background(), "k")

	if primary.setCalls != 1 || fallback.setCalls != 1 {
		t.Fatalf("expected set called on both caches, got primary=%d fallback=%d", primary.setCalls, fallback.setCalls)
	}
	if primary.delCalls != 1 || fallback.delCalls != 1 {
		t.Fatalf("expected delete called on both caches, got primary=%d fallback=%d", primary.delCalls, fallback.delCalls)
	}
}
