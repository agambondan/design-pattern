package inmem

import (
	"context"
	"sync"
)

type Queue struct {
	mu     sync.Mutex
	items  [][]byte
}

func New() *Queue { return &Queue{} }

func (q *Queue) Enqueue(_ context.Context, _ string, payload []byte) error {
	q.mu.Lock()
	q.items = append(q.items, payload)
	q.mu.Unlock()
	return nil
}

func (q *Queue) Dequeue(_ context.Context, _ string) ([]byte, error) {
	q.mu.Lock()
	defer q.mu.Unlock()
	if len(q.items) == 0 {
		return nil, nil
	}
	payload := q.items[0]
	q.items = q.items[1:]
	return payload, nil
}

func (q *Queue) Ack(context.Context, string, []byte) error  { return nil }
func (q *Queue) Nack(context.Context, string, []byte) error { return nil }
