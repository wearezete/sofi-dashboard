package httpapi

import (
	"context"
	"errors"
	"fmt"
	"log/slog"
	"net/http"

	"github.com/sofi-io/sofi-dashboard/internal/config"
	"github.com/sofi-io/sofi-dashboard/internal/models"
)

type Server struct {
	server *http.Server
	config config.HTTPConfig
	logger *slog.Logger
}

func NewServer(cfg config.HTTPConfig, handler http.Handler, logger *slog.Logger) (*Server, error) {
	if err := validateHTTPConfig(cfg); err != nil {
		return nil, err
	}

	if handler == nil {
		return nil, fmt.Errorf("%w: handler is required", models.ErrInvalidHTTPConfig)
	}

	if logger == nil {
		return nil, fmt.Errorf("%w: logger is required", models.ErrInvalidHTTPConfig)
	}

	server := &http.Server{
		Addr:              cfg.Address,
		Handler:           handler,
		ReadHeaderTimeout: cfg.ReadHeaderTimeout,
		ReadTimeout:       cfg.ReadTimeout,
		WriteTimeout:      cfg.WriteTimeout,
		IdleTimeout:       cfg.IdleTimeout,
		MaxHeaderBytes:    cfg.MaxHeaderBytes,
		ErrorLog: slog.NewLogLogger(
			logger.Handler(),
			slog.LevelError,
		),
	}

	return &Server{
		server: server,
		config: cfg,
		logger: logger,
	}, nil
}

func (s *Server) Run(ctx context.Context) error {
	if ctx.Err() != nil {
		return ctx.Err()
	}

	errCh := make(chan error, 1)

	go func() {
		errCh <- s.server.ListenAndServe()
	}()

	s.logger.Info("http server starting", "address", s.config.Address)

	select {
	case err := <-errCh:
		if errors.Is(err, http.ErrServerClosed) {
			return nil
		}

		return fmt.Errorf("http server: %w", err)

	case <-ctx.Done():
		s.logger.Info("http server shutting down")
	}

	shutdownCtx, cancel := context.WithTimeout(
		context.Background(),
		s.config.ShutdownTimeout,
	)
	defer cancel()

	if err := s.server.Shutdown(shutdownCtx); err != nil {
		closeErr := s.server.Close()

		return errors.Join(fmt.Errorf("shutdown http server: %w", err), closeErr)
	}

	if err := <-errCh; err != nil && !errors.Is(err, http.ErrServerClosed) {
		return fmt.Errorf("http server: %w", err)
	}

	s.logger.Info("http server stopped")

	return nil
}

func validateHTTPConfig(cfg config.HTTPConfig) error {
	switch {
	case cfg.Address == "":
		return fmt.Errorf("%w: address is required", models.ErrInvalidHTTPConfig)

	case cfg.ReadHeaderTimeout <= 0:
		return fmt.Errorf("%w: invalid read header timeout", models.ErrInvalidHTTPConfig)

	case cfg.ReadTimeout <= 0:
		return fmt.Errorf("%w: invalid read timeout", models.ErrInvalidHTTPConfig)

	case cfg.WriteTimeout <= 0:
		return fmt.Errorf("%w: invalid write timeout", models.ErrInvalidHTTPConfig)

	case cfg.IdleTimeout <= 0:
		return fmt.Errorf("%w: invalid idle timeout", models.ErrInvalidHTTPConfig)

	case cfg.ShutdownTimeout <= 0:
		return fmt.Errorf("%w: invalid shutdown timeout", models.ErrInvalidHTTPConfig)

	case cfg.MaxHeaderBytes <= 0:
		return fmt.Errorf("%w: invalid max header bytes", models.ErrInvalidHTTPConfig)
	}

	return nil
}
