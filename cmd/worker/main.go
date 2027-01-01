package main

import (
	"context"
	"log/slog"
	"os"
	"os/signal"
	"syscall"
	"time"

	"github.com/sofi-io/sofi-dashboard/internal/database"
	"github.com/sofi-io/sofi-dashboard/internal/processes"
	"github.com/sofi-io/sofi-dashboard/internal/repositories"
	"github.com/sofi-io/sofi-dashboard/internal/services"
	"github.com/sofi-io/sofi-dashboard/internal/worker"

	"github.com/sofi-io/sofi-dashboard/internal/config"
)

func main() {
	logger := slog.New(slog.NewJSONHandler(os.Stdout, &slog.HandlerOptions{Level: slog.LevelDebug}))
	ctx, stop := signal.NotifyContext(context.Background(), os.Interrupt, syscall.SIGTERM)
	defer stop()

	cfg, err := config.LoadAPIConfig()
	if err != nil {
		logger.Error("Error no banco")
	}
	dbCtx, cancel := context.WithTimeout(ctx, 10*time.Second)
	db, err := database.NewPool(dbCtx, cfg.DatabaseURL)
	cancel()

	if err != nil {
		logger.Error("Error no banco")
	}
	defer db.Close()

	// Repositories
	seasonRepository := repositories.NewSeasonRepository(db)
	teamRepository := repositories.NewTeamRepository(db)

	// Services
	teamService := services.NewTeamService(teamRepository)

	// Processes
	discovery := processes.NewDiscovery(logger, seasonRepository, teamService)

	// Worker
	w, err := worker.New(
		logger,

		worker.Routine{
			Name:     "discovery",
			Interval: 600 * time.Second,
			Timeout:  300 * time.Second,
			Process:  discovery,
		},
	)

	if err != nil {
		logger.Error("failed to create worker", "error", err)
		os.Exit(1)
	}

	w.Run(ctx)
}
