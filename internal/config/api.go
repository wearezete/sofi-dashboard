package config

import (
	"fmt"
	"os"
	"strings"

	"github.com/sofi-io/sofi-dashboard/internal/models"
)

type APIConfig struct {
	HTTP        HTTPConfig
	DatabaseURL string
	AdminToken  string
}

func LoadAPIConfig() (APIConfig, error) {
	cfg := APIConfig{
		HTTP:        DefaultHTTPConfig(),
		DatabaseURL: strings.TrimSpace(os.Getenv("DATABASE_URL")),
		AdminToken:  os.Getenv("ADMIN_TOKEN"),
	}

	if address := strings.TrimSpace(os.Getenv("HTTP_ADDRESS")); address != "" {
		cfg.HTTP.Address = address
	}

	if cfg.DatabaseURL == "" {
		return APIConfig{}, fmt.Errorf("%w: DATABASE_URL is required", models.ErrInvalidAPIConfig)
	}

	if len(strings.TrimSpace(cfg.AdminToken)) < 32 {
		return APIConfig{}, models.ErrInvalidAdminToken
	}

	return cfg, nil
}
