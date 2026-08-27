package redis

import (
	"context"
	"time"

	goredis "github.com/redis/go-redis/v9"
)

type Queue struct {
	client *goredis.Client
}

func New(addr, password string, db int) (*Queue, error) {
	client := goredis.NewClient(&goredis.Options{Addr: addr, Password: password, DB: db})
	if err := client.Ping(context.Background()).Err(); err != nil {
		return nil, err
	}
	return &Queue{client: client}, nil
}

func (q *Queue) key(topic string) string { return "queue:" + topic }

func (q *Queue) Enqueue(ctx context.Context, topic string, payload []byte) error {
	return q.client.LPush(ctx, q.key(topic), payload).Err()
}

func (q *Queue) Dequeue(ctx context.Context, topic string) ([]byte, error) {
	res, err := q.client.BRPop(ctx, time.Second, q.key(topic)).Result()
	if err == goredis.Nil {
		return nil, nil
	}
	if err != nil {
		return nil, err
	}
	if len(res) < 2 {
		return nil, nil
	}
	return []byte(res[1]), nil
}

func (q *Queue) Ack(context.Context, string, []byte) error  { return nil }
func (q *Queue) Nack(context.Context, string, []byte) error { return nil }
