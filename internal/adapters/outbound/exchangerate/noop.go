package exchangerate

import "context"

type Noop struct{}

func New() *Noop { return &Noop{} }

func (n *Noop) Rate(context.Context, string, string, string) (float64, error) { return 1, nil }
