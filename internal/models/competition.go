package models

import (
	"time"

	"github.com/google/uuid"
)

type Competition struct {
	ID        uuid.UUID `json:"id"`
	Slug      string    `json:"slug"`
	Name      string    `json:"name"`
	Status    string    `json:"status"`
	CreatedAt time.Time `json:"created_at"`
	UpdatedAt time.Time `json:"updated_at"`
}

type CompetitionRequest struct {
	Name   string `json:"name"`
	Season string `json:"season"`
	Source string `json:"source"`
	URL    string `json:"url"`
}
