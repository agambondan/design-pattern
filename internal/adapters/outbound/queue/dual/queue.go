package dual

import (
	"context"

	port "github.com/agambondan/design-pattern/internal/port/pattern_lab_service"
)

type Queue struct {
	primary  port.Queue
	fallback port.Queue
}

func New(primary port.Queue, fallback port.Queue) *Queue {
	return &Queue{primary: primary, fallback: fallback}
}

func (q *Queue) Enqueue(ctx context.Context, topic string, payload []byte) error {
	if q.primary != nil {
		if err := q.primary.Enqueue(ctx, topic, payload); err == nil {
			return nil
		}
	}
	if q.fallback != nil {
		return q.fallback.Enqueue(ctx, topic, payload)
	}
	return nil
}

func (q *Queue) Dequeue(ctx context.Context, topic string) ([]byte, error) {
	if q.primary != nil {
		if payload, err := q.primary.Dequeue(ctx, topic); err == nil && payload != nil {
			return payload, nil
		}
	}
	if q.fallback != nil {
		return q.fallback.Dequeue(ctx, topic)
	}
	return nil, nil
}

func (q *Queue) Ack(ctx context.Context, topic string, payload []byte) error {
	if q.primary != nil {
		_ = q.primary.Ack(ctx, topic, payload)
	}
	if q.fallback != nil {
		_ = q.fallback.Ack(ctx, topic, payload)
	}
	return nil
}

func (q *Queue) Nack(ctx context.Context, topic string, payload []byte) error {
	if q.primary != nil {
		_ = q.primary.Nack(ctx, topic, payload)
	}
	if q.fallback != nil {
		_ = q.fallback.Nack(ctx, topic, payload)
	}
	return nil
}
