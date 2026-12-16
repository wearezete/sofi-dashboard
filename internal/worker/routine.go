package worker

import (
	"context"
	"errors"
	"log/slog"
	"time"
)

type Routine struct {
	Name     string
	Interval time.Duration
	Timeout  time.Duration
	Process  Process
}

func (r *Routine) validate() error {
	switch {
	case r.Name == "":
		return errors.New("routine name is required")
	case r.Interval <= 0:
		return errors.New("routine interval must be greater than zero")
	case r.Timeout <= 0:
		return errors.New("routine timeout must be greater than zero")
	case r.Process == nil:
		return errors.New("routine process is required")
	}
	return nil
}

func (r *Routine) run(ctx context.Context, logger *slog.Logger) {
	logger = logger.With("routine", r.Name)
	logger.Info(
		"starting routine",
		"interval", r.Interval,
		"timeout", r.Timeout,
	)
	defer logger.Info("stopping routine")

	for ctx.Err() == nil {
		r.execute(ctx, logger)

		timer := time.NewTimer(r.Interval)
		select {
		case <-ctx.Done():
			timer.Stop()
			return
		case <-timer.C:
		}
	}
}

func (r *Routine) execute(ctx context.Context, logger *slog.Logger) {
	runCtx, cancel := context.WithTimeout(ctx, r.Timeout)
	defer cancel()

	startAt := time.Now()
	logger.Debug("executing routine")

	err := r.Process.runOnce(runCtx)
	if err == nil {
		err = runCtx.Err()
	}

	duration := time.Since(startAt)
	switch {
	case ctx.Err() != nil:
		logger.Debug("routine execution canceled", "duration", duration)

	case err != nil:
		logger.Error(
			"routine execution failed",
			"duration", duration,
			"error", err,
		)

	default:
		logger.Debug("routine execution completed", "duration", duration)
	}
}
