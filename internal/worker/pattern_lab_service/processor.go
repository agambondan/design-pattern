package worker

import (
	"context"
	"encoding/json"
	"errors"
	"time"

	port "github.com/agambondan/design-pattern/internal/port/pattern_lab_service"
	pb "github.com/agambondan/design-pattern/pkg"
)

// Processor consumes queued commands for PatternLabService.
type Processor struct {
	usecase port.PatternLabServiceUsecase
	queue   port.Queue
	topics  []string
}

func New(usecase port.PatternLabServiceUsecase, queue port.Queue) *Processor {
	return &Processor{
		usecase: usecase,
		queue:   queue,
		topics:  []string{"post_journal", "reverse_entry"},
	}
}

func (p *Processor) Process(ctx context.Context) error {
	if p.queue == nil {
		return errors.New("queue is required")
	}
	if p.usecase == nil {
		return errors.New("usecase is required")
	}

	for {
		select {
		case <-ctx.Done():
			return ctx.Err()
		default:
		}

		processed := false
		for _, topic := range p.topics {
			payload, err := p.queue.Dequeue(ctx, topic)
			if err != nil {
				return err
			}
			if len(payload) == 0 {
				continue
			}
			processed = true
			var req pb.RunPatternRequest
			if err := json.Unmarshal(payload, &req); err != nil {
				_ = p.queue.Nack(ctx, topic, payload)
				continue
			}
			if req.Operation == "" {
				req.Operation = topic
			}
			if _, err := p.usecase.RunCommand(ctx, &req); err != nil {
				_ = p.queue.Nack(ctx, topic, payload)
				continue
			}
			_ = p.queue.Ack(ctx, topic, payload)
		}
		if !processed {
			time.Sleep(200 * time.Millisecond)
		}
	}
}
