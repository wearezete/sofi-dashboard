package main

import (
	"context"
	"fmt"
	"log/slog"
	"os"
	"os/signal"
	"syscall"
	"time"

	"github.com/sofi-io/sofi-dashboard/internal/config"
	"github.com/sofi-io/sofi-dashboard/internal/database"
	"github.com/sofi-io/sofi-dashboard/internal/handlers"
	"github.com/sofi-io/sofi-dashboard/internal/httpapi"
	"github.com/sofi-io/sofi-dashboard/internal/repositories"
	"github.com/sofi-io/sofi-dashboard/internal/services"
)

func main() {
	logger := slog.New(
		slog.NewJSONHandler(os.Stdout, nil),
	).With("component", "api")

	ctx, stop := signal.NotifyContext(
		context.Background(),
		os.Interrupt,
		syscall.SIGTERM,
	)
	defer stop()

	if err := run(ctx, logger); err != nil {
		logger.Error("api failed", "error", err)
		os.Exit(1)
	}
}

func run(ctx context.Context, logger *slog.Logger) error {
	// Configuration.
	cfg, err := config.LoadAPIConfig()
	if err != nil {
		return fmt.Errorf("load configuration: %w", err)
	}

	// Database.
	dbCtx, cancel := context.WithTimeout(ctx, 10*time.Second)
	db, err := database.NewPool(dbCtx, cfg.DatabaseURL)
	cancel()

	if err != nil {
		return fmt.Errorf("initialize database: %w", err)
	}
	defer db.Close()

	// Repositories.
	competitionRepository := repositories.NewCompetitionRepository(db)
	// seasonRepository := repositories.NewSeasonRepository(db)

	// Services.
	competitionService := services.NewCompetitionService(competitionRepository)
	// seasonService := services.NewSeasonService(seasonRepository)

	// Handlers.
	// seasonHandler := handlers.NewSeasonHandler(seasonService)
	competitionHandler := handlers.NewCompetitionHandler(competitionService)

	// Authentication.
	admin, err := httpapi.RequireAdmin(cfg.AdminToken)
	if err != nil {
		return fmt.Errorf("initialize authentication: %w", err)
	}

	// Router.
	router := httpapi.NewRouter(competitionHandler, admin)

	// Middlewares.
	handler := httpapi.RequestLogger(logger)(httpapi.RecoverPanic(logger)(router))

	// HTTP server.
	server, err := httpapi.NewServer(cfg.HTTP, handler, logger)
	if err != nil {
		return fmt.Errorf("initialize HTTP server: %w", err)
	}

	return server.Run(ctx)
}
