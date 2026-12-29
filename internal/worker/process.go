package worker

import "context"

type Process interface {
	RunOnce(ctx context.Context) error
}

type ProcessFunc func(ctx context.Context) error

func (f ProcessFunc) RunOnce(ctx context.Context) error {
	return f(ctx)
}
