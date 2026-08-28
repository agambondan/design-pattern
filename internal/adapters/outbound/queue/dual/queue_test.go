package dual

import (
	"context"
	"errors"
	"testing"
)

type errQueue struct{}

func (errQueue) Enqueue(context.Context, string, []byte) error { return errors.New("primary down") }
func (errQueue) Dequeue(context.Context, string) ([]byte, error) {
	return nil, errors.New("primary down")
}
func (errQueue) Ack(context.Context, string, []byte) error  { return nil }
func (errQueue) Nack(context.Context, string, []byte) error { return nil }

type memQueue struct{ items [][]byte }

func (m *memQueue) Enqueue(_ context.Context, _ string, payload []byte) error {
	m.items = append(m.items, payload)
	return nil
}

func (m *memQueue) Dequeue(_ context.Context, _ string) ([]byte, error) {
	if len(m.items) == 0 {
		return nil, nil
	}
	p := m.items[0]
	m.items = m.items[1:]
	return p, nil
}
func (m *memQueue) Ack(context.Context, string, []byte) error  { return nil }
func (m *memQueue) Nack(context.Context, string, []byte) error { return nil }

func TestDualQueueFallback(t *testing.T) {
	fallback := &memQueue{}
	q := New(errQueue{}, fallback)
	payload := []byte("ok")
	if err := q.Enqueue(context.Background(), "t", payload); err != nil {
		t.Fatalf("enqueue: %v", err)
	}
	got, err := q.Dequeue(context.Background(), "t")
	if err != nil {
		t.Fatalf("dequeue: %v", err)
	}
	if string(got) != string(payload) {
		t.Fatalf("expected %s got %s", payload, got)
	}
}
