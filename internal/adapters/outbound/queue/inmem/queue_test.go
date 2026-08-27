package inmem

import (
	"context"
	"testing"
)

func TestQueueEnqueueDequeue(t *testing.T) {
	q := New()
	payload := []byte("hello")
	if err := q.Enqueue(context.Background(), "topic", payload); err != nil {
		t.Fatalf("enqueue: %v", err)
	}
	got, err := q.Dequeue(context.Background(), "topic")
	if err != nil {
		t.Fatalf("dequeue: %v", err)
	}
	if string(got) != string(payload) {
		t.Fatalf("expected %s got %s", payload, got)
	}
}
