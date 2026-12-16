package worker

import "context"

type Process interface {
	runOnce(ctx context.Context) error
}

type ProcessFunc func(ctx context.Context) error

func (f ProcessFunc) runOnce(ctx context.Context) error {
	return f(ctx)
}
