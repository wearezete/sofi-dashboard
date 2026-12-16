package worker

import (
	"context"
	"errors"
	"fmt"
	"log/slog"
	"sync"
)

type Worker struct {
	routines []Routine
	logger   *slog.Logger
}

func New(logger *slog.Logger, routines ...Routine) (*Worker, error) {
	if logger == nil {
		logger = slog.Default()
	}

	if len(routines) == 0 {
		return nil, errors.New("at least one routine is required")
	}

	names := make(map[string]struct{}, len(routines))
	for _, r := range routines {
		if err := r.validate(); err != nil {
			return nil, err
		}

		if _, exists := names[r.Name]; exists {
			return nil, fmt.Errorf("duplicate routine name: %s", r.Name)
		}
		names[r.Name] = struct{}{}
	}

	return &Worker{
		routines: append([]Routine(nil), routines...),
		logger:   logger,
	}, nil
}

func (w *Worker) Run(ctx context.Context) {
	var wg sync.WaitGroup

	w.logger.Info(
		"starting worker",
		"routines", len(w.routines),
	)

	for _, r := range w.routines {
		wg.Add(1)
		go func(r Routine) {
			defer wg.Done()
			r.run(ctx, w.logger)
		}(r)
	}

	wg.Wait()
	w.logger.Info("stopping worker")
}
