package eventbus

import "context"

type Inmem struct{}

func New() *Inmem { return &Inmem{} }

func (b *Inmem) Publish(context.Context, string, any) error { return nil }
