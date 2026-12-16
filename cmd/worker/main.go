package main

import (
	"context"
	"log/slog"
	"os"
	"os/signal"
	"syscall"
	"time"

	"github.com/sofi-io/sofi-dashboard/internal/worker"
)

func main() {
	logger := slog.New(slog.NewJSONHandler(os.Stdout, &slog.HandlerOptions{Level: slog.LevelDebug}))
	ctx, stop := signal.NotifyContext(
		context.Background(),
		os.Interrupt,
		syscall.SIGTERM,
	)
	defer stop()

	w, err := worker.New(
		logger,

		worker.Routine{
			Name:     "discovery",
			Interval: 10 * time.Second,
			Timeout:  5 * time.Second,
			Process:  simulate(logger, "discovery", 2*time.Second),
		},

		worker.Routine{
			Name:     "downloader",
			Interval: 5 * time.Second,
			Timeout:  10 * time.Second,
			Process:  simulate(logger, "downloader", 2*time.Second),
		},

		worker.Routine{
			Name:     "extractor",
			Interval: 2 * time.Second,
			Timeout:  5 * time.Second,
			Process:  simulate(logger, "extractor", 1*time.Second),
		},
	)

	if err != nil {
		logger.Error("failed to create worker", "error", err)
		os.Exit(1)
	}

	w.Run(ctx)
}

func simulate(logger *slog.Logger, name string, duration time.Duration) worker.ProcessFunc {
	return func(ctx context.Context) error {
		logger.Info("processing",
			"process", name,
		)

		timer := time.NewTimer(duration)
		defer timer.Stop()

		select {
		case <-ctx.Done():
			return ctx.Err()

		case <-timer.C:
			logger.Info("processing completed",
				"process", name,
			)

			return nil
		}
	}
}
